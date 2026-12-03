package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestQuestDateInAsiaKolkataBoundaries(t *testing.T) {
	// 18:29 UTC on Dec 1 == 23:59 IST on Dec 1
	beforeMidnightIST := time.Date(2026, 12, 1, 18, 29, 0, 0, time.UTC)
	if got := questDateStringInLocation(beforeMidnightIST, "Asia/Kolkata"); got != "2026-12-01" {
		t.Errorf("23:59 IST: expected 2026-12-01, got %s", got)
	}

	// 18:31 UTC on Dec 1 == 00:01 IST on Dec 2 (crossed IST midnight, still Dec 1 in UTC)
	afterMidnightIST := time.Date(2026, 12, 1, 18, 31, 0, 0, time.UTC)
	if got := questDateStringInLocation(afterMidnightIST, "Asia/Kolkata"); got != "2026-12-02" {
		t.Errorf("00:01 IST: expected 2026-12-02, got %s", got)
	}
	if utcGot := questDateStringInLocation(afterMidnightIST, "UTC"); utcGot != "2026-12-01" {
		t.Errorf("00:01 IST in UTC: expected 2026-12-01, got %s", utcGot)
	}

	// 23:59 UTC on Dec 1 == 05:29 IST on Dec 2
	before0530IST := time.Date(2026, 12, 1, 23, 59, 0, 0, time.UTC)
	if got := questDateStringInLocation(before0530IST, "Asia/Kolkata"); got != "2026-12-02" {
		t.Errorf("05:29 IST: expected 2026-12-02, got %s", got)
	}

	// 00:01 UTC on Dec 2 == 05:31 IST on Dec 2
	after0530IST := time.Date(2026, 12, 2, 0, 1, 0, 0, time.UTC)
	if got := questDateStringInLocation(after0530IST, "Asia/Kolkata"); got != "2026-12-02" {
		t.Errorf("05:31 IST: expected 2026-12-02, got %s", got)
	}

	// Invalid timezone safely falls back to UTC
	if got := questDateStringInLocation(before0530IST, "Invalid/Zone"); got != "2026-12-01" {
		t.Errorf("invalid timezone fallback: expected 2026-12-01 (UTC), got %s", got)
	}
}

func TestEvaluateQuestCompletionXP(t *testing.T) {
	// Valid: >= 3 sets and >= 8s per set
	xp, suspicious := evaluateQuestCompletionXP(120, 3, 24, 0)
	if suspicious || xp != 120 {
		t.Errorf("valid completion: expected xp=120 suspicious=false, got xp=%d suspicious=%v", xp, suspicious)
	}

	// Suspicious: fewer than MinQuestSets (3) -> 25% XP
	xpLowSets, suspLowSets := evaluateQuestCompletionXP(120, 2, 60, 0)
	if !suspLowSets || xpLowSets != 30 {
		t.Errorf("low sets: expected xp=30 suspicious=true, got xp=%d suspicious=%v", xpLowSets, suspLowSets)
	}

	// Suspicious: too fast (< 8s per set -> 4 sets * 8 = 32s, given 15s) -> 25% XP
	xpFast, suspFast := evaluateQuestCompletionXP(120, 4, 15, 0)
	if !suspFast || xpFast != 30 {
		t.Errorf("too fast: expected xp=30 suspicious=true, got xp=%d suspicious=%v", xpFast, suspFast)
	}

	// Daily XP cap enforced
	xpCapped, suspCapped := evaluateQuestCompletionXP(120, 4, 40, DailyQuestXPCap-50)
	if suspCapped || xpCapped != 50 {
		t.Errorf("daily cap: expected xp=50 suspicious=false, got xp=%d suspicious=%v", xpCapped, suspCapped)
	}

	xpZeroCap, _ := evaluateQuestCompletionXP(120, 4, 40, DailyQuestXPCap)
	if xpZeroCap != 0 {
		t.Errorf("daily cap reached: expected xp=0, got %d", xpZeroCap)
	}
}

func TestCalisthenicsUnlockUnknownSkillReturns404(t *testing.T) {
	server := NewServer(&Config{JWTSecret: "test-secret"}, nil)
	handler := server.Routes()

	token, err := generateAccessToken("test-secret", "user-1")
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/calisthenics/skills/nonexistent_skill/unlock", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown skill, got %d (%s)", rec.Code, rec.Body.String())
	}
}
