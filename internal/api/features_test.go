package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setBaseRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/test?sslmode=disable")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("PUBLIC_HOSTNAME", "localhost")
}

func TestLoadConfigFeatureCompetitionParsing(t *testing.T) {
	setBaseRequiredEnv(t)

	// Default: FEATURE_COMPETITION unset -> false
	t.Setenv("FEATURE_COMPETITION", "")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.Features.Competition || cfg.Features.AICounter {
		t.Fatalf("expected Competition and AICounter to default to false, got %+v", cfg.Features)
	}

	// Enabled: FEATURE_COMPETITION=true -> both true
	t.Setenv("FEATURE_COMPETITION", "true")
	cfgOn, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if !cfgOn.Features.Competition || !cfgOn.Features.AICounter {
		t.Fatalf("expected Competition and AICounter to be true, got %+v", cfgOn.Features)
	}

	// Disabled explicitly: FEATURE_COMPETITION=false -> both false
	t.Setenv("FEATURE_COMPETITION", "false")
	cfgOff, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfgOff.Features.Competition || cfgOff.Features.AICounter {
		t.Fatalf("expected Competition and AICounter to be false, got %+v", cfgOff.Features)
	}
}

func TestGetFeatureFlagsPublicNoAuth(t *testing.T) {
	cfg := &Config{
		JWTSecret: "test-secret",
		Features: FeatureFlags{
			Competition: false,
			AICounter:   false,
		},
	}
	server := NewServer(cfg, nil)
	handler := server.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/config/features", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK without auth token, got %d: %s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=") {
		t.Errorf("expected cache-friendly Cache-Control header, got %q", cc)
	}

	var body FeatureFlags
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Competition || body.AICounter {
		t.Errorf("expected {competition: false, ai_counter: false}, got %+v", body)
	}
}

func TestCompetitionEndpointsReturn503WhenDisabled(t *testing.T) {
	cfg := &Config{
		JWTSecret: "test-secret",
		Features: FeatureFlags{
			Competition: false,
			AICounter:   false,
		},
	}
	server := NewServer(cfg, nil)
	handler := server.Routes()

	token, err := generateAccessToken(cfg.JWTSecret, "user-123")
	if err != nil {
		t.Fatalf("failed to issue access token: %v", err)
	}

	cases := []struct {
		method string
		path   string
		auth   bool
	}{
		{http.MethodGet, "/api/competition/leaderboard", false},
		{http.MethodGet, "/api/competition/attempts/mine", true},
		{http.MethodPost, "/api/competition/attempts", true},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.auth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s: expected 503 Service Unavailable, got %d (%s)", tc.method, tc.path, rec.Code, rec.Body.String())
			continue
		}

		var errBody map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
			t.Errorf("%s %s: failed to decode 503 JSON: %v", tc.method, tc.path, err)
			continue
		}
		if errBody["error"] != "coming soon" || errBody["code"] != "FEATURE_DISABLED" {
			t.Errorf("%s %s: unexpected 503 payload: %+v", tc.method, tc.path, errBody)
		}
	}

	// Admin pending-attempts endpoint stays reachable (returns 403 for non-admin without DB, NOT 503).
	adminReq := httptest.NewRequest(http.MethodGet, "/api/admin/attempts/pending", nil)
	adminReq.Header.Set("Authorization", "Bearer "+token)
	adminRec := httptest.NewRecorder()
	handler.ServeHTTP(adminRec, adminReq)
	if adminRec.Code == http.StatusServiceUnavailable {
		t.Errorf("expected /api/admin/attempts/pending to stay reachable when competition is off, got 503")
	}
}

func TestCompetitionEndpointsNormalBehaviorWhenEnabled(t *testing.T) {
	cfg := &Config{
		JWTSecret: "test-secret",
		Features: FeatureFlags{
			Competition: true,
			AICounter:   true,
		},
	}
	server := NewServer(cfg, nil)
	handler := server.Routes()

	token, err := generateAccessToken(cfg.JWTSecret, "user-123")
	if err != nil {
		t.Fatalf("failed to issue access token: %v", err)
	}

	// Invalid exercise reaches handler and returns 400 (not 503).
	lbReq := httptest.NewRequest(http.MethodGet, "/api/competition/leaderboard?exercise=squat", nil)
	lbRec := httptest.NewRecorder()
	handler.ServeHTTP(lbRec, lbReq)
	if lbRec.Code != http.StatusBadRequest {
		t.Errorf("GET /api/competition/leaderboard when enabled: expected 400 for invalid exercise, got %d (%s)", lbRec.Code, lbRec.Body.String())
	}

	// Invalid JSON reaches handler and returns 400 (not 503).
	postReq := httptest.NewRequest(http.MethodPost, "/api/competition/attempts", strings.NewReader("{bad"))
	postReq.Header.Set("Authorization", "Bearer "+token)
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusBadRequest {
		t.Errorf("POST /api/competition/attempts when enabled: expected 400 for bad JSON, got %d (%s)", postRec.Code, postRec.Body.String())
	}
}
