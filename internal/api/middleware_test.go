package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireOriginMiddleware(t *testing.T) {
	server := &Server{
		cfg: &Config{
			PublicHostname: "app.example.com",
			JWTSecret:      "test-secret-at-least-32-chars-long",
		},
	}

	handler := server.requireOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	// Case 1: cookie + bad Origin = 403
	{
		req := httptest.NewRequest(http.MethodPost, "/api/habits", nil)
		req.Header.Set("Cookie", "session=xyz123")
		req.Header.Set("Origin", "https://evil.com")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("cookie + bad Origin: expected status 403, got %d", rec.Code)
		}
	}

	// Case 1b: cookie + missing Origin = 403
	{
		req := httptest.NewRequest(http.MethodPost, "/api/habits", nil)
		req.Header.Set("Cookie", "session=xyz123")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("cookie + missing Origin: expected status 403, got %d", rec.Code)
		}
	}

	// Case 2: cookie + good Origin = 200
	{
		req := httptest.NewRequest(http.MethodPost, "/api/habits", nil)
		req.Header.Set("Cookie", "session=xyz123")
		req.Header.Set("Origin", "https://app.example.com")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("cookie + good Origin: expected status 200, got %d", rec.Code)
		}
	}

	// Case 3: bearer without cookie = allowed (200)
	{
		req := httptest.NewRequest(http.MethodPost, "/api/habits", nil)
		req.Header.Set("Authorization", "Bearer some-bearer-token")
		// No Cookie header
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("bearer without cookie: expected status 200, got %d", rec.Code)
		}
	}

	// Case 4: mobile without cookie or origin = allowed (200)
	{
		req := httptest.NewRequest(http.MethodPost, "/api/auth/signup", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("unauthenticated without cookie: expected status 200, got %d", rec.Code)
		}
	}
}
