package api

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"
)

// ctxKey is a private type for context keys so this package never collides
// with keys set by other packages.
type ctxKey int

const userIDContextKey ctxKey = iota

// contextWithUserID attaches the authenticated user's id to ctx.
func contextWithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}

// userIDFromContext reads the user id set by requireAuth.
func userIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDContextKey).(string)
	return userID, ok
}

// isMobileClient reports whether the request was sent by the mobile app.
func isMobileClient(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Client")), "mobile")
}

// accessTokenFromRequest reads the access token from an "Authorization: Bearer <token>"
// header (preferred for mobile or API clients) or falls back to the access_token
// cookie (the web flow).
func accessTokenFromRequest(r *http.Request) (string, bool) {
	if auth := r.Header.Get("Authorization"); auth != "" {
		trimmed := strings.TrimSpace(auth)
		if len(trimmed) > 7 && strings.EqualFold(trimmed[:7], "bearer ") {
			token := strings.TrimSpace(trimmed[7:])
			if token != "" {
				return token, true
			}
		}
	}
	if cookie, err := r.Cookie("access_token"); err == nil && cookie.Value != "" {
		return cookie.Value, true
	}
	return "", false
}

// requireAuth verifies the caller's access token (bearer header or cookie)
// and puts the user id in the request context, or responds 401 if it's
// missing/invalid/expired.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := accessTokenFromRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		userID, err := parseAccessToken(s.cfg.JWTSecret, token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		next.ServeHTTP(w, r.WithContext(contextWithUserID(r.Context(), userID)))
	})
}

// requireOrigin rejects state-changing /api/* requests (POST/PUT/PATCH/DELETE)
// whose Origin header doesn't match PUBLIC_HOSTNAME.
//
// Mobile clients (X-Client: mobile) skip this check ONLY when carrying a valid
// Bearer token (no cookie-based bypass, which prevents CSRF attacks where a malicious
// web page tries to spoof X-Client: mobile to use ambient browser cookies).
// Unauthenticated mobile auth requests (/api/auth/*) also skip Origin check ONLY
// if no ambient auth cookies are attached.
func (s *Server) requireOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isStateChangingMethod(r.Method) && strings.HasPrefix(r.URL.Path, "/api/") {
			if isMobileClient(r) {
				// 1. Authenticated mobile request with valid Bearer token
				if auth := r.Header.Get("Authorization"); auth != "" {
					trimmed := strings.TrimSpace(auth)
					if len(trimmed) > 7 && strings.EqualFold(trimmed[:7], "bearer ") {
						token := strings.TrimSpace(trimmed[7:])
						if _, err := parseAccessToken(s.cfg.JWTSecret, token); err == nil {
							// Valid Bearer token: browser cannot forge cross-origin with custom header
							// without preflight. Safe to skip Origin check.
							next.ServeHTTP(w, r)
							return
						}
					}
				}

				// 2. Unauthenticated mobile auth endpoints (login, signup, etc.) and telemetry events
				// Safe to skip Origin check ONLY if no auth cookies are present.
				if strings.HasPrefix(r.URL.Path, "/api/auth/") || r.URL.Path == "/api/events" {
					hasCookie := false
					if c, err := r.Cookie("access_token"); err == nil && c.Value != "" {
						hasCookie = true
					}
					if c, err := r.Cookie("refresh_token"); err == nil && c.Value != "" {
						hasCookie = true
					}
					if !hasCookie {
						next.ServeHTTP(w, r)
						return
					}
				}

				// If X-Client: mobile is sent with cookies only or invalid Bearer token,
				// do NOT bypass Origin check.
			}

			origin := r.Header.Get("Origin")
			if origin == "" || !originMatchesHost(origin, s.cfg.PublicHostname) {
				writeError(w, http.StatusForbidden, "origin not allowed")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func isStateChangingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func originMatchesHost(origin, hostname string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), hostname)
}

// statusRecorder wraps a ResponseWriter to capture the status code written,
// for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// loggingMiddleware logs client IP, method, path, status and duration for every
// request, without logging sensitive data (tokens, credentials, headers, bodies).
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		ip := clientIP(r)
		duration := time.Since(start).Round(time.Millisecond)
		log.Printf("%s %s %s %d %s", ip, r.Method, r.URL.Path, rec.status, duration)
	})
}

// recoverMiddleware turns a panic anywhere downstream into a logged 500
// instead of crashing the process.
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v\n%s", err, debug.Stack())
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()

		next.ServeHTTP(w, r)
	})
}
