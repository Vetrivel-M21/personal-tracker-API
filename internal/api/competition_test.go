package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestValidateAttemptInput(t *testing.T) {
	// Valid pushup
	if err := validateAttemptInput("pushup", 50, "manual"); err != nil {
		t.Errorf("expected valid pushup attempt, got error: %v", err)
	}

	// Valid pullup with video
	if err := validateAttemptInput("pullup", 20, "video"); err != nil {
		t.Errorf("expected valid pullup attempt, got error: %v", err)
	}

	// Valid ai_count
	if err := validateAttemptInput("pushup", 100, "ai_count"); err != nil {
		t.Errorf("expected valid ai_count attempt, got error: %v", err)
	}

	// Invalid exercise
	if err := validateAttemptInput("squat", 30, "manual"); err == nil {
		t.Errorf("expected error for invalid exercise 'squat'")
	}

	// Zero & negative reps
	if err := validateAttemptInput("pushup", 0, "manual"); err == nil {
		t.Errorf("expected error for zero reps")
	}
	if err := validateAttemptInput("pushup", -1, "manual"); err == nil {
		t.Errorf("expected error for negative reps")
	}

	// Exceeding max reps
	if err := validateAttemptInput("pushup", 5001, "manual"); err == nil {
		t.Errorf("expected error for reps > 5000")
	}

	// Invalid proof type
	if err := validateAttemptInput("pushup", 30, "photo"); err == nil {
		t.Errorf("expected error for invalid proof type 'photo'")
	}
}

func TestParseLeaderboardParams(t *testing.T) {
	// 1. Defaults
	req1 := httptest.NewRequest("GET", "/api/competition/leaderboard", nil)
	p1, err := parseLeaderboardParams(req1)
	if err != nil {
		t.Fatalf("unexpected error parsing default params: %v", err)
	}
	if p1.Exercise != "pushup" || p1.Scope != "global" || p1.Period != "all_time" {
		t.Errorf("unexpected defaults: %+v", p1)
	}
	if p1.Limit != defaultLeaderboardLimit || p1.Offset != 0 {
		t.Errorf("unexpected default pagination: limit=%d, offset=%d", p1.Limit, p1.Offset)
	}

	// 2. Custom valid parameters
	req2 := httptest.NewRequest("GET", "/api/competition/leaderboard?exercise=pullup&scope=district&period=week&district=Chennai&limit=25&offset=50", nil)
	p2, err := parseLeaderboardParams(req2)
	if err != nil {
		t.Fatalf("unexpected error parsing custom params: %v", err)
	}
	if p2.Exercise != "pullup" || p2.Scope != "district" || p2.Period != "week" {
		t.Errorf("unexpected custom values: %+v", p2)
	}
	if p2.District == nil || *p2.District != "Chennai" {
		t.Errorf("expected district 'Chennai', got %v", p2.District)
	}
	if p2.Limit != 25 || p2.Offset != 50 {
		t.Errorf("expected limit=25, offset=50, got limit=%d, offset=%d", p2.Limit, p2.Offset)
	}
	if p2.Since == nil {
		t.Errorf("expected weekly since timestamp to be populated")
	}

	// 3. Invalid exercise
	req3 := httptest.NewRequest("GET", "/api/competition/leaderboard?exercise=running", nil)
	if _, err := parseLeaderboardParams(req3); err == nil {
		t.Errorf("expected error for invalid exercise 'running'")
	}

	// 4. Invalid scope
	req4 := httptest.NewRequest("GET", "/api/competition/leaderboard?scope=planet", nil)
	if _, err := parseLeaderboardParams(req4); err == nil {
		t.Errorf("expected error for invalid scope 'planet'")
	}

	// 5. Invalid period
	req5 := httptest.NewRequest("GET", "/api/competition/leaderboard?period=year", nil)
	if _, err := parseLeaderboardParams(req5); err == nil {
		t.Errorf("expected error for invalid period 'year'")
	}
}

func TestReferralCodeGenerator(t *testing.T) {
	code1 := generateReferralCode()
	code2 := generateReferralCode()

	if len(code1) != 8 {
		t.Errorf("expected referral code length 8, got %d (%s)", len(code1), code1)
	}
	if len(code2) != 8 {
		t.Errorf("expected referral code length 8, got %d (%s)", len(code2), code2)
	}
	if code1 == code2 {
		t.Errorf("consecutive referral codes should be different: %s == %s", code1, code2)
	}
}

func TestAttemptSubmissionRateLimit(t *testing.T) {
	cfg := &Config{
		RateLimitEnabled:        true,
		RateLimitWritePerMinute: 60,
	}
	limiter := NewRateLimiter(cfg)

	userID := "user-athlete-1"
	// Test user hitting submission limit (max 15/hour)
	for i := 0; i < maxAttemptsPerHour; i++ {
		allowed, _ := limiter.Allow("attempt:user:"+userID, maxAttemptsPerHour, time.Hour)
		if !allowed {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}

	// 16th attempt must be rejected
	allowed, retryAfter := limiter.Allow("attempt:user:"+userID, maxAttemptsPerHour, time.Hour)
	if allowed {
		t.Fatalf("16th attempt should be blocked by rate limiter")
	}
	if retryAfter <= 0 {
		t.Errorf("expected positive retryAfter duration")
	}

	// Another user should still be allowed
	otherAllowed, _ := limiter.Allow("attempt:user:user-athlete-2", maxAttemptsPerHour, time.Hour)
	if !otherAllowed {
		t.Fatalf("different user should be allowed")
	}
}

func TestAdminReviewAuthorization(t *testing.T) {
	server := &Server{
		cfg: &Config{
			JWTSecret:      "test-secret-at-least-32-chars-long",
			PublicHostname: "localhost",
		},
	}

	// Request to admin endpoints without admin privileges (or nil pool) must fail safely with 403
	req := httptest.NewRequest("GET", "/api/admin/attempts/pending", nil)
	rec := httptest.NewRecorder()

	server.handleAdminListPendingAttempts(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for non-admin, got %d", rec.Code)
	}

	var errResp map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &errResp)
	if errResp["error"] != "admin access required" {
		t.Errorf("expected 'admin access required', got %q", errResp["error"])
	}

	// PATCH admin review also rejects non-admin
	patchReq := httptest.NewRequest("PATCH", "/api/admin/attempts/some-id", bytes.NewReader([]byte(`{"status":"verified"}`)))
	patchReq.SetPathValue("id", "some-id")
	patchRec := httptest.NewRecorder()

	server.handleAdminReviewAttempt(patchRec, patchReq)
	if patchRec.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for non-admin review, got %d", patchRec.Code)
	}

	// New moderation endpoints also reject non-admin
	repListReq := httptest.NewRequest("GET", "/api/admin/attempts/reports", nil)
	repListRec := httptest.NewRecorder()
	server.handleAdminListReports(repListRec, repListReq)
	if repListRec.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for non-admin report list, got %d", repListRec.Code)
	}

	repPatchReq := httptest.NewRequest("PATCH", "/api/admin/attempts/reports/r1", bytes.NewReader([]byte(`{"status":"resolved"}`)))
	repPatchReq.SetPathValue("id", "r1")
	repPatchRec := httptest.NewRecorder()
	server.handleAdminReviewReport(repPatchRec, repPatchReq)
	if repPatchRec.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for non-admin report review, got %d", repPatchRec.Code)
	}

	banReq := httptest.NewRequest("PATCH", "/api/admin/users/u1/arena-status", bytes.NewReader([]byte(`{"banned":true}`)))
	banReq.SetPathValue("id", "u1")
	banRec := httptest.NewRecorder()
	server.handleAdminSetArenaStatus(banRec, banReq)
	if banRec.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for non-admin arena ban, got %d", banRec.Code)
	}
}

func TestValidateVideoURL(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	if u, err := validateVideoURL(nil); err != nil || u != nil {
		t.Fatalf("expected nil,nil for nil URL, got %v,%v", u, err)
	}
	if u, err := validateVideoURL(strPtr("https://youtube.com/shorts/abc123")); err != nil || u == nil {
		t.Fatalf("expected valid https URL, got %v,%v", u, err)
	}
	if _, err := validateVideoURL(strPtr("http://youtube.com/shorts/abc123")); err == nil {
		t.Errorf("expected error for insecure http:// URL")
	}
	if _, err := validateVideoURL(strPtr("javascript:alert(1)")); err == nil {
		t.Errorf("expected error for javascript: URL")
	}
	if _, err := validateVideoURL(strPtr("not-a-url")); err == nil {
		t.Errorf("expected error for invalid URL")
	}
}

func TestEvaluateAttemptAnomaly(t *testing.T) {
	intPtr := func(i int) *int { return &i }

	// Clean AI push-up set
	clean := submitAttemptRequest{
		Exercise:           "pushup",
		Reps:               25,
		ProofType:          "ai_count",
		SessionDurationSec: intPtr(45),
		AvgRepDurationMs:   intPtr(1600),
		MinRepDurationMs:   intPtr(1200),
		HalfRepsRejected:   2,
	}
	if f := evaluateAttemptAnomaly(clean, "pushup", "ai_count"); f != nil {
		t.Errorf("expected clean attempt to have nil flag, got %q", *f)
	}

	// Missing AI telemetry
	missing := submitAttemptRequest{Exercise: "pushup", Reps: 20, ProofType: "ai_count"}
	if f := evaluateAttemptAnomaly(missing, "pushup", "ai_count"); f == nil || *f != "missing_ai_telemetry" {
		t.Errorf("expected missing_ai_telemetry flag, got %v", f)
	}

	// Impossibly fast pace
	fast := submitAttemptRequest{
		Exercise:           "pushup",
		Reps:               30,
		ProofType:          "ai_count",
		SessionDurationSec: intPtr(20),
		AvgRepDurationMs:   intPtr(450),
	}
	if f := evaluateAttemptAnomaly(fast, "pushup", "ai_count"); f == nil || *f != "pace_too_fast" {
		t.Errorf("expected pace_too_fast flag, got %v", f)
	}

	// High reps without video
	highManual := submitAttemptRequest{Exercise: "pullup", Reps: 55, ProofType: "manual"}
	if f := evaluateAttemptAnomaly(highManual, "pullup", "manual"); f == nil || *f != "high_reps_no_video" {
		t.Errorf("expected high_reps_no_video flag, got %v", f)
	}
}

func TestLeaderboardCacheAndThresholds(t *testing.T) {
	cache := newLeaderboardCache()
	items := []LeaderboardEntry{{Rank: 1, UserID: "u1", BestReps: 40}}
	cache.set("k1", items, 1)

	got, total, ok := cache.get("k1")
	if !ok || total != 1 || len(got) != 1 || got[0].BestReps != 40 {
		t.Fatalf("unexpected cache hit: ok=%v total=%d got=%+v", ok, total, got)
	}

	cache.invalidateAll()
	if _, _, ok := cache.get("k1"); ok {
		t.Fatalf("expected cache miss after invalidateAll")
	}

	srv := &Server{cfg: &Config{ArenaMinCompetitorsPerRegion: 5}}
	if got := srv.minCompetitorsForScope("global"); got != 0 {
		t.Errorf("expected 0 min competitors for global, got %d", got)
	}
	if got := srv.minCompetitorsForScope("city"); got != 5 {
		t.Errorf("expected 5 min competitors for city, got %d", got)
	}
}

