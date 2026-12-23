package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicLandingAndLegalPages(t *testing.T) {
	srv := NewServer(&Config{JWTSecret: "test-secret"}, nil)
	handler := srv.Routes()

	cases := []struct {
		path    string
		snippet string
	}{
		{"/", "E-Ranker"},
		{"/privacy-policy", "Privacy Policy | E-Ranker"},
		{"/privacy", "Privacy Policy | E-Ranker"},
		{"/terms-of-service", "Terms of Service | E-Ranker"},
		{"/terms", "Terms of Service | E-Ranker"},
		{"/account-deletion", "Account &amp; Data Deletion"},
		{"/delete-account", "Account &amp; Data Deletion"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected GET %s -> 200, got %d", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.snippet) {
			t.Fatalf("expected GET %s body to contain %q", tc.path, tc.snippet)
		}
	}
}

