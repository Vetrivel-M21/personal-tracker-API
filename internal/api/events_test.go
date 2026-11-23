package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateEventName(t *testing.T) {
	validEvents := []string{
		"signup",
		"attempt_submitted",
		"share_tapped",
		"invite_link_opened",
		"invited_signup",
		"challenge_viewed",
		"SIGNUP",
		" Share_Tapped ",
	}

	for _, name := range validEvents {
		if err := validateEventName(name); err != nil {
			t.Errorf("expected '%s' to be valid, got: %v", name, err)
		}
	}

	invalidEvents := []string{
		"",
		"   ",
		"random_event",
		"hack_database",
		"drop_tables",
	}

	for _, name := range invalidEvents {
		if err := validateEventName(name); err == nil {
			t.Errorf("expected '%s' to fail validation", name)
		}
	}
}

func TestRecordEventSafeWithNilPool(t *testing.T) {
	server := &Server{
		cfg: &Config{
			JWTSecret: "test-secret-at-least-32-chars-long",
		},
	}

	err := server.RecordEvent(context.Background(), CreateGrowthEventInput{
		EventName: "share_tapped",
		Metadata: map[string]any{
			"platform": "whatsapp",
		},
	})
	if err != nil {
		t.Errorf("expected nil pool to fail safely without returning error, got: %v", err)
	}
}

func TestHandleRecordEventValidation(t *testing.T) {
	server := &Server{
		cfg: &Config{
			JWTSecret:      "test-secret-at-least-32-chars-long",
			PublicHostname: "localhost",
		},
	}

	// 1. Invalid JSON
	req1 := httptest.NewRequest(http.MethodPost, "/api/events", bytes.NewReader([]byte(`invalid-json`)))
	rec1 := httptest.NewRecorder()
	server.handleRecordEvent(rec1, req1)
	if rec1.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request on invalid JSON, got: %d", rec1.Code)
	}

	// 2. Invalid event name
	payload2 := []byte(`{"event_name": "malicious_hack", "metadata": {}}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/events", bytes.NewReader(payload2))
	rec2 := httptest.NewRecorder()
	server.handleRecordEvent(rec2, req2)
	if rec2.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request on unrecognized event, got: %d", rec2.Code)
	}

	// 3. Valid unauthenticated event (e.g. invite_link_opened) with nil pool
	payload3 := []byte(`{"event_name": "invite_link_opened", "metadata": {"referral_code": "TEST88"}}`)
	req3 := httptest.NewRequest(http.MethodPost, "/api/events", bytes.NewReader(payload3))
	rec3 := httptest.NewRecorder()
	server.handleRecordEvent(rec3, req3)
	if rec3.Code != http.StatusCreated {
		t.Errorf("expected 201 Created for valid event, got: %d", rec3.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec3.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response JSON: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("expected success: true, got: %v", resp["success"])
	}
}

func TestHandleGetGrowthMetricsAuthorization(t *testing.T) {
	server := &Server{
		cfg: &Config{
			JWTSecret:      "test-secret-at-least-32-chars-long",
			PublicHostname: "localhost",
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/events/stats", nil)
	rec := httptest.NewRecorder()

	server.handleGetGrowthMetrics(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for unauthenticated / non-admin caller, got: %d", rec.Code)
	}
}

