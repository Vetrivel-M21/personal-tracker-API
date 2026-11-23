package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTokenBucket(t *testing.T) {
	// Capacity 3, refill 1 token per second
	b := newTokenBucket(3, 1)

	// Burst 3 tokens
	for i := 0; i < 3; i++ {
		allowed, _ := b.allow(1.0)
		if !allowed {
			t.Fatalf("expected token %d to be allowed", i+1)
		}
	}

	// 4th token should be rejected
	allowed, retryAfter := b.allow(1.0)
	if allowed {
		t.Fatalf("expected 4th token to be blocked")
	}
	if retryAfter <= 0 {
		t.Errorf("expected positive retryAfter, got %v", retryAfter)
	}
}

func TestRateLimiterAllow(t *testing.T) {
	cfg := &Config{
		RateLimitEnabled:              true,
		RateLimitLoginPerMinute:       2,
		RateLimitSignupPerHour:        2,
		RateLimitPasswordResetPerHour: 2,
		RateLimitWritePerMinute:       2,
	}
	limiter := NewRateLimiter(cfg)

	// First two requests for IP 1.2.3.4 allowed
	allowed, _ := limiter.Allow("login:ip:1.2.3.4", 2, time.Minute)
	if !allowed {
		t.Fatalf("expected request 1 allowed")
	}
	allowed, _ = limiter.Allow("login:ip:1.2.3.4", 2, time.Minute)
	if !allowed {
		t.Fatalf("expected request 2 allowed")
	}

	// 3rd request from same IP rejected
	allowed, retryAfter := limiter.Allow("login:ip:1.2.3.4", 2, time.Minute)
	if allowed {
		t.Fatalf("expected request 3 to be blocked")
	}
	if retryAfter < time.Second {
		t.Errorf("expected retryAfter >= 1s, got %v", retryAfter)
	}

	// Different IP should still be allowed
	allowed, _ = limiter.Allow("login:ip:5.6.7.8", 2, time.Minute)
	if !allowed {
		t.Fatalf("expected different IP to be allowed")
	}
}

func TestRateLimiterDisabled(t *testing.T) {
	cfg := &Config{
		RateLimitEnabled:        false,
		RateLimitLoginPerMinute: 1,
	}
	limiter := NewRateLimiter(cfg)

	for i := 0; i < 10; i++ {
		allowed, _ := limiter.Allow("login:ip:1.2.3.4", 1, time.Minute)
		if !allowed {
			t.Fatalf("expected all requests allowed when rate limiting is disabled")
		}
	}
}

func TestRateLimitMiddleware_RepeatedBadLogins(t *testing.T) {
	cfg := &Config{
		RateLimitEnabled:              true,
		RateLimitLoginPerMinute:       3, // Limit to 3 per minute for this test
		RateLimitSignupPerHour:        10,
		RateLimitPasswordResetPerHour: 5,
		RateLimitWritePerMinute:       60,
	}
	s := &Server{
		cfg:     cfg,
		limiter: NewRateLimiter(cfg),
	}

	// Mock downstream login handler simulating bad login attempts (returns 401)
	handler := s.rateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
	}))

	loginBody := map[string]string{
		"username": "attacker",
		"password": "wrongpassword",
	}
	bodyBytes, _ := json.Marshal(loginBody)

	// Send 3 bad login attempts - all should pass rate limiter and reach handler (returning 401)
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(bodyBytes))
		req.RemoteAddr = "192.168.1.100:12345"
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected status 401, got %d", i+1, rec.Code)
		}
	}

	// 4th bad login attempt must be BLOCKED by rate limiter with 429
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(bodyBytes))
	req.RemoteAddr = "192.168.1.100:12345"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429 Too Many Requests, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	retryAfter := rec.Header().Get("Retry-After")
	if retryAfter == "" {
		t.Errorf("expected Retry-After header to be set")
	}

	var errResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("failed to decode 429 JSON response: %v", err)
	}
	if errResp["error"] == nil || errResp["message"] == nil {
		t.Errorf("expected error and message fields in 429 response, got: %v", errResp)
	}
}

func TestRateLimitMiddleware_HealthzBypassed(t *testing.T) {
	cfg := &Config{
		RateLimitEnabled:        true,
		RateLimitLoginPerMinute: 1,
	}
	s := &Server{
		cfg:     cfg,
		limiter: NewRateLimiter(cfg),
	}

	called := false
	handler := s.rateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("healthz should never be rate limited, got status %d", rec.Code)
		}
	}
	if !called {
		t.Errorf("handler was not called")
	}
}

func TestRateLimitMiddleware_WritePerUser(t *testing.T) {
	cfg := &Config{
		RateLimitEnabled:        true,
		RateLimitWritePerMinute: 2,
	}
	s := &Server{
		cfg:     cfg,
		limiter: NewRateLimiter(cfg),
	}

	handler := s.rateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// User A makes 2 write requests
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/habits", bytes.NewReader([]byte("{}")))
		req.RemoteAddr = "10.0.0.1:1111"
		req = req.WithContext(contextWithUserID(req.Context(), "user-a"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, rec.Code)
		}
	}

	// User A's 3rd request gets rate limited
	reqA := httptest.NewRequest(http.MethodPost, "/api/habits", bytes.NewReader([]byte("{}")))
	reqA.RemoteAddr = "10.0.0.1:1111"
	reqA = reqA.WithContext(contextWithUserID(reqA.Context(), "user-a"))
	recA := httptest.NewRecorder()
	handler.ServeHTTP(recA, reqA)
	if recA.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 for user A, got %d", recA.Code)
	}

	// User B from the same IP is still allowed!
	reqB := httptest.NewRequest(http.MethodPost, "/api/habits", bytes.NewReader([]byte("{}")))
	reqB.RemoteAddr = "10.0.0.1:1111"
	reqB = reqB.WithContext(contextWithUserID(reqB.Context(), "user-b"))
	recB := httptest.NewRecorder()
	handler.ServeHTTP(recB, reqB)
	if recB.Code != http.StatusOK {
		t.Fatalf("expected 200 for user B, got %d", recB.Code)
	}
}

