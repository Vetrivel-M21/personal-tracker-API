package api

import (
	"testing"
	"time"
)

func intPtr(v int) *int          { return &v }
func floatPtr(v float64) *float64 { return &v }
func strPtr(v string) *string    { return &v }

func TestValidateUserProfileInputEnumsAndBounds(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	// Valid full profile (adult)
	req := putUserProfileRequest{
		HeightCm:         intPtr(175),
		WeightKg:         floatPtr(72.5),
		Sex:              strPtr("male"),
		PrimaryGoal:      strPtr("muscle"),
		Experience:       strPtr("m6to24"),
		TrainingWeekdays: []int{1, 3, 5},
		SessionMinutes:   intPtr(45),
		Equipment:        strPtr("gym"),
		Limitations:      []string{"knee"},
		HealthFlags:      []string{"other"},
		Units:            strPtr("metric"),
		DateOfBirth:      strPtr("1998-05-10"),
		Timezone:         strPtr("Asia/Kolkata"),
	}
	dob, under18, err := validateUserProfileInput(req, nil, now)
	if err != nil {
		t.Fatalf("expected valid profile, got error: %v", err)
	}
	if dob == nil || under18 {
		t.Fatalf("expected adult DOB parsed and under18=false, got dob=%v under18=%v", dob, under18)
	}

	// Under 18 (16 years old) sets conservative flag
	req16 := putUserProfileRequest{DateOfBirth: strPtr("2010-01-01")}
	_, under18Teen, err := validateUserProfileInput(req16, nil, now)
	if err != nil {
		t.Fatalf("expected 16yo to be allowed, got error: %v", err)
	}
	if !under18Teen {
		t.Errorf("expected isUnder18=true for 16yo")
	}

	// Under 13 (12 years old) rejected
	req12 := putUserProfileRequest{DateOfBirth: strPtr("2014-01-01")}
	if _, _, err := validateUserProfileInput(req12, nil, now); err == nil {
		t.Errorf("expected under-13 DOB to be rejected")
	}

	// Invalid bounds and enums
	invalidCases := []struct {
		name string
		req  putUserProfileRequest
	}{
		{"height too low", putUserProfileRequest{HeightCm: intPtr(99)}},
		{"height too high", putUserProfileRequest{HeightCm: intPtr(251)}},
		{"weight too low", putUserProfileRequest{WeightKg: floatPtr(24.9)}},
		{"weight too high", putUserProfileRequest{WeightKg: floatPtr(300.1)}},
		{"invalid sex", putUserProfileRequest{Sex: strPtr("unknown")}},
		{"invalid goal", putUserProfileRequest{PrimaryGoal: strPtr("bulk_fast")}},
		{"invalid experience", putUserProfileRequest{Experience: strPtr("pro")}},
		{"invalid equipment", putUserProfileRequest{Equipment: strPtr("crossfit_box")}},
		{"invalid limitation", putUserProfileRequest{Limitations: []string{"back_pain_free_text"}}},
		{"invalid health_flag", putUserProfileRequest{HealthFlags: []string{"free text notes"}}},
		{"invalid weekday 0", putUserProfileRequest{TrainingWeekdays: []int{0}}},
		{"invalid weekday 8", putUserProfileRequest{TrainingWeekdays: []int{8}}},
		{"invalid units", putUserProfileRequest{Units: strPtr("stones")}},
		{"invalid timezone", putUserProfileRequest{Timezone: strPtr("Mars/Olympus")}},
	}

	for _, tc := range invalidCases {
		if _, _, err := validateUserProfileInput(tc.req, nil, now); err == nil {
			t.Errorf("%s: expected validation error, got nil", tc.name)
		}
	}
}
