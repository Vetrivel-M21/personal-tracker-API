package api

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// tokenBucket implements a thread-safe token bucket rate limiter.
type tokenBucket struct {
	tokens     float64
	capacity   float64
	refillRate float64 // tokens added per second
	lastRefill time.Time
}

func newTokenBucket(capacity float64, refillRate float64) *tokenBucket {
	return &tokenBucket{
		tokens:     capacity,
		capacity:   capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (b *tokenBucket) allow(cost float64) (bool, time.Duration) {
	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.lastRefill = now

	b.tokens += elapsed * b.refillRate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}

	if b.tokens >= cost {
		b.tokens -= cost
		return true, 0
	}

	missing := cost - b.tokens
	retrySeconds := math.Ceil(missing / b.refillRate)
	if retrySeconds < 1 {
		retrySeconds = 1
	}
	return false, time.Duration(retrySeconds) * time.Second
}

// RateLimiter manages rate limit buckets per key with thread safety and automatic cleanup.
type RateLimiter struct {
	mu          sync.Mutex
	buckets     map[string]*tokenBucket
	lastCleanup time.Time

	enabled             bool
	loginLimit          int
	signupLimit         int
	passwordResetLimit  int
	writeLimit          int
}

// NewRateLimiter creates a RateLimiter initialized from process config.
func NewRateLimiter(cfg *Config) *RateLimiter {
	return &RateLimiter{
		buckets:            make(map[string]*tokenBucket),
		lastCleanup:        time.Now(),
		enabled:            cfg.RateLimitEnabled,
		loginLimit:         cfg.RateLimitLoginPerMinute,
		signupLimit:        cfg.RateLimitSignupPerHour,
		passwordResetLimit: cfg.RateLimitPasswordResetPerHour,
		writeLimit:         cfg.RateLimitWritePerMinute,
	}
}

// clientIP extracts the client IP address from standard proxy headers or RemoteAddr.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		ip := strings.TrimSpace(parts[0])
		if ip != "" {
			return ip
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		ip := strings.TrimSpace(xri)
		if ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

// cleanupLocked removes buckets that have not been refilled or accessed in over an hour.
func (rl *RateLimiter) cleanupLocked(now time.Time) {
	if now.Sub(rl.lastCleanup) < 5*time.Minute {
		return
	}
	rl.lastCleanup = now
	for k, b := range rl.buckets {
		if now.Sub(b.lastRefill) > time.Hour {
			delete(rl.buckets, k)
		}
	}
}

// Allow reports whether a request for the given key is allowed under the rate limit.
func (rl *RateLimiter) Allow(key string, limit int, window time.Duration) (bool, time.Duration) {
	if !rl.enabled || limit <= 0 {
		return true, 0
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.cleanupLocked(now)

	bucket, ok := rl.buckets[key]
	capacity := float64(limit)
	refillRate := capacity / window.Seconds()

	if !ok {
		bucket = newTokenBucket(capacity, refillRate)
		rl.buckets[key] = bucket
	} else {
		// Update bucket parameters if configuration changes dynamically
		bucket.capacity = capacity
		bucket.refillRate = refillRate
	}

	return bucket.allow(1.0)
}

// peekUsername safely inspects a JSON request body for a "username" string without consuming the body.
func peekUsername(r *http.Request) string {
	if r.Body == nil {
		return ""
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return ""
	}
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	var payload struct {
		Username string `json:"username"`
	}
	_ = json.Unmarshal(bodyBytes, &payload)
	return strings.ToLower(strings.TrimSpace(payload.Username))
}

// rateLimitMiddleware returns a middleware that applies rate limits to auth and write endpoints.
func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.limiter == nil || !s.limiter.enabled || r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}

		ip := clientIP(r)
		path := r.URL.Path
		method := r.Method

		// 1. Login rate limit (per IP and per username)
		if method == http.MethodPost && (path == "/api/auth/login" || path == "/api/auth/google") {
			allowed, retryAfter := s.limiter.Allow("login:ip:"+ip, s.limiter.loginLimit, time.Minute)
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
				writeError(w, http.StatusTooManyRequests, "too many login attempts, please try again later")
				return
			}

			if path == "/api/auth/login" {
				if username := peekUsername(r); username != "" {
					allowedUser, retryAfterUser := s.limiter.Allow("login:user:"+username, s.limiter.loginLimit, time.Minute)
					if !allowedUser {
						w.Header().Set("Retry-After", strconv.Itoa(int(retryAfterUser.Seconds())))
						writeError(w, http.StatusTooManyRequests, "too many login attempts for this account, please try again later")
						return
					}
				}
			}

			next.ServeHTTP(w, r)
			return
		}

		// 2. Signup rate limit (per IP)
		if method == http.MethodPost && path == "/api/auth/signup" {
			allowed, retryAfter := s.limiter.Allow("signup:ip:"+ip, s.limiter.signupLimit, time.Hour)
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
				writeError(w, http.StatusTooManyRequests, "too many signups from this IP, please try again later")
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		// 3. Password reset rate limit (per IP and per username)
		if method == http.MethodPost && (path == "/api/auth/forgot-password" || path == "/api/auth/reset-password") {
			allowed, retryAfter := s.limiter.Allow("pwdreset:ip:"+ip, s.limiter.passwordResetLimit, time.Hour)
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
				writeError(w, http.StatusTooManyRequests, "too many password reset attempts, please try again later")
				return
			}

			if username := peekUsername(r); username != "" {
				allowedUser, retryAfterUser := s.limiter.Allow("pwdreset:user:"+username, s.limiter.passwordResetLimit, time.Hour)
				if !allowedUser {
					w.Header().Set("Retry-After", strconv.Itoa(int(retryAfterUser.Seconds())))
					writeError(w, http.StatusTooManyRequests, "too many password reset attempts for this account, please try again later")
					return
				}
			}

			next.ServeHTTP(w, r)
			return
		}

		// 3b. Public feature flags config (per IP)
		if method == http.MethodGet && path == "/api/config/features" {
			allowed, retryAfter := s.limiter.Allow("features:ip:"+ip, s.limiter.writeLimit, time.Minute)
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
				writeError(w, http.StatusTooManyRequests, "too many requests, please slow down")
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		// 4. General write endpoints (POST, PUT, PATCH, DELETE)
		if isStateChangingMethod(method) && strings.HasPrefix(path, "/api/") {
			var limitKey string
			if userID, ok := userIDFromContext(r.Context()); ok && userID != "" {
				limitKey = "write:user:" + userID
			} else {
				limitKey = "write:ip:" + ip
			}

			allowed, retryAfter := s.limiter.Allow(limitKey, s.limiter.writeLimit, time.Minute)
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
				writeError(w, http.StatusTooManyRequests, "too many requests, please slow down")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

