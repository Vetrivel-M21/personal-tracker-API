package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestComputeProgressXPDeduplicatesAndUsesHabitRewards(t *testing.T) {
	xpMap := map[string]int{
		"h1": 15,
		"h2": 25,
	}
	// Duplicate h1 should only count once, unknown h3 falls back to 10
	got := computeProgressXP([]string{"h1", "h1", "h2", "h3"}, 1.5, xpMap)
	// 15 + 25 + 10 + int(1.5 * 20 = 30) = 80
	if got != 80 {
		t.Fatalf("expected 80 XP, got %d", got)
	}
}

func TestIsHabitScheduledForWeekday(t *testing.T) {
	// Mon (bit 0 = 1) + Wed (bit 2 = 4) + Fri (bit 4 = 16) = 21
	const mwf int16 = 21
	if !isHabitScheduledForWeekday(mwf, time.Monday) {
		t.Errorf("expected Monday scheduled for mask %d", mwf)
	}
	if isHabitScheduledForWeekday(mwf, time.Tuesday) {
		t.Errorf("expected Tuesday NOT scheduled for mask %d", mwf)
	}
	if !isHabitScheduledForWeekday(mwf, time.Wednesday) {
		t.Errorf("expected Wednesday scheduled for mask %d", mwf)
	}
	if !isHabitScheduledForWeekday(127, time.Sunday) {
		t.Errorf("expected Sunday scheduled for mask 127")
	}
}

func TestCreateHabitValidationRejectsInvalidType(t *testing.T) {
	server := NewServer(&Config{JWTSecret: "test-secret"}, nil)
	handler := server.Routes()

	token, err := generateAccessToken("test-secret", "user-1")
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/habits",
		bytes.NewBufferString(`{"name":"Hydrate","habit_type":"invalid_type"}`),
	)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid habit_type, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestUpsertProgressValidationRejectsOutOfRangeVitals(t *testing.T) {
	server := NewServer(&Config{JWTSecret: "test-secret"}, nil)
	handler := server.Routes()

	token, err := generateAccessToken("test-secret", "user-1")
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/progress/2026-12-07",
		bytes.NewBufferString(`{"completed_habit_ids":[],"mood":"Good","energy":9}`),
	)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for out-of-range energy, got %d (%s)", rec.Code, rec.Body.String())
	}
}
