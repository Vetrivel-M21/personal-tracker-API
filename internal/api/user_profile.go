package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var (
	validSexValues = map[string]bool{
		"male": true, "female": true, "other": true, "na": true,
	}
	validPrimaryGoals = map[string]bool{
		"muscle": true, "strength": true, "fat_loss": true,
		"skills": true, "endurance": true, "general": true,
	}
	validExperienceLevels = map[string]bool{
		"none": true, "under6m": true, "m6to24": true, "over2y": true,
	}
	validEquipmentTypes = map[string]bool{
		"none": true, "home_basic": true, "gym": true,
	}
	validLimitationTags = map[string]bool{
		"knee": true, "lower_back": true, "shoulder": true,
		"wrist_elbow": true, "ankle_hip": true,
	}
	validHealthFlagTags = map[string]bool{
		"heart_bp": true, "chest_pain_dizziness": true,
		"recent_surgery_injury": true, "pregnancy_postpartum": true,
		"other": true,
	}
	validUnitsValues = map[string]bool{
		"metric": true, "imperial": true,
	}
)

type UserProfileResponse struct {
	UserID                string   `json:"user_id"`
	HeightCm              *int     `json:"height_cm"`
	WeightKg              *float64 `json:"weight_kg"`
	Sex                   *string  `json:"sex"`
	PrimaryGoal           string   `json:"primary_goal"`
	Experience            string   `json:"experience"`
	TrainingWeekdays      []int    `json:"training_weekdays"`
	SessionMinutes        int      `json:"session_minutes"`
	Equipment             string   `json:"equipment"`
	Limitations           []string `json:"limitations"`
	HealthFlags           []string `json:"health_flags"`
	ClearanceAck          bool     `json:"clearance_ack"`
	Units                 string   `json:"units"`
	ConsentVersion        *string  `json:"consent_version"`
	ConsentAt             *string  `json:"consent_at"`
	OnboardingCompletedAt *string  `json:"onboarding_completed_at"`
	DateOfBirth           *string  `json:"date_of_birth"`
	Age                   *int     `json:"age"`
	IsUnder18             bool     `json:"is_under_18"`
	Timezone              string   `json:"timezone"`
}

type putUserProfileRequest struct {
	HeightCm            *int     `json:"height_cm"`
	WeightKg            *float64 `json:"weight_kg"`
	Sex                 *string  `json:"sex"`
	PrimaryGoal         *string  `json:"primary_goal"`
	Experience          *string  `json:"experience"`
	TrainingWeekdays    []int    `json:"training_weekdays"`
	SessionMinutes      *int     `json:"session_minutes"`
	Equipment           *string  `json:"equipment"`
	Limitations         []string `json:"limitations"`
	HealthFlags         []string `json:"health_flags"`
	ClearanceAck        *bool    `json:"clearance_ack"`
	Units               *string  `json:"units"`
	DateOfBirth         *string  `json:"date_of_birth"`
	Timezone            *string  `json:"timezone"`
	OnboardingCompleted *bool    `json:"onboarding_completed"`
}

type postConsentRequest struct {
	ConsentVersion string `json:"consent_version"`
}

func validateStringSliceEnum(values []string, allowed map[string]bool, field string) ([]string, error) {
	if len(values) == 0 {
		return []string{}, nil
	}
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		v := strings.ToLower(strings.TrimSpace(raw))
		if !allowed[v] {
			return nil, fmt.Errorf("invalid %s option: %s", field, v)
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out, nil
}

func validateWeekdays(days []int) ([]int, error) {
	if len(days) == 0 {
		return []int{}, nil
	}
	seen := make(map[int]bool, len(days))
	out := make([]int, 0, len(days))
	for _, d := range days {
		if d < 1 || d > 7 {
			return nil, fmt.Errorf("training_weekdays must contain values between 1 and 7")
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out, nil
}

func validateUserProfileInput(req putUserProfileRequest, existingDOB *time.Time, now time.Time) (parsedDOB *time.Time, isUnder18 bool, err error) {
	if req.HeightCm != nil && (*req.HeightCm < 100 || *req.HeightCm > 250) {
		return nil, false, errors.New("height_cm must be between 100 and 250")
	}
	if req.WeightKg != nil && (*req.WeightKg < 25 || *req.WeightKg > 300) {
		return nil, false, errors.New("weight_kg must be between 25 and 300")
	}
	if req.Sex != nil && strings.TrimSpace(*req.Sex) != "" {
		s := strings.ToLower(strings.TrimSpace(*req.Sex))
		if !validSexValues[s] {
			return nil, false, errors.New("invalid sex value")
		}
	}
	if req.PrimaryGoal != nil {
		g := strings.ToLower(strings.TrimSpace(*req.PrimaryGoal))
		if !validPrimaryGoals[g] {
			return nil, false, errors.New("invalid primary_goal value")
		}
	}
	if req.Experience != nil {
		e := strings.ToLower(strings.TrimSpace(*req.Experience))
		if !validExperienceLevels[e] {
			return nil, false, errors.New("invalid experience value")
		}
	}
	if req.Equipment != nil {
		eq := strings.ToLower(strings.TrimSpace(*req.Equipment))
		if !validEquipmentTypes[eq] {
			return nil, false, errors.New("invalid equipment value")
		}
	}
	if req.SessionMinutes != nil && (*req.SessionMinutes < 15 || *req.SessionMinutes > 180) {
		return nil, false, errors.New("session_minutes must be between 15 and 180")
	}
	if req.Units != nil {
		u := strings.ToLower(strings.TrimSpace(*req.Units))
		if !validUnitsValues[u] {
			return nil, false, errors.New("invalid units value")
		}
	}
	if _, err := validateWeekdays(req.TrainingWeekdays); err != nil {
		return nil, false, err
	}
	if _, err := validateStringSliceEnum(req.Limitations, validLimitationTags, "limitations"); err != nil {
		return nil, false, err
	}
	if _, err := validateStringSliceEnum(req.HealthFlags, validHealthFlagTags, "health_flags"); err != nil {
		return nil, false, err
	}
	if req.Timezone != nil && strings.TrimSpace(*req.Timezone) != "" {
		if _, err := time.LoadLocation(strings.TrimSpace(*req.Timezone)); err != nil {
			return nil, false, errors.New("invalid IANA timezone")
		}
	}

	effectiveDOB := existingDOB
	if req.DateOfBirth != nil && strings.TrimSpace(*req.DateOfBirth) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.DateOfBirth))
		if err != nil {
			return nil, false, errors.New("please enter a valid date_of_birth (YYYY-MM-DD)")
		}
		if err := validateDateOfBirth(parsed); err != nil {
			return nil, false, err
		}
		parsedDOB = &parsed
		effectiveDOB = &parsed
	}

	if effectiveDOB != nil {
		age := ageFromDOB(*effectiveDOB, now)
		if age < 13 {
			return nil, false, errors.New("you must be at least 13 years old to use this service")
		}
		if age < 18 {
			isUnder18 = true
		}
	}

	return parsedDOB, isUnder18, nil
}

func loadUserProfile(ctx context.Context, db dbExecutor, userID string) (UserProfileResponse, error) {
	var dob *time.Time
	var tz string
	if err := db.QueryRow(ctx, `SELECT date_of_birth, timezone FROM users WHERE id = $1`, userID).Scan(&dob, &tz); err != nil {
		return UserProfileResponse{}, err
	}

	resp := UserProfileResponse{
		UserID:           userID,
		PrimaryGoal:      "general",
		Experience:       "none",
		TrainingWeekdays: []int{},
		SessionMinutes:   30,
		Equipment:        "none",
		Limitations:      []string{},
		HealthFlags:      []string{},
		Units:            "metric",
		Timezone:         tz,
	}
	resp.DateOfBirth, resp.Age = formatDOBAndAge(dob)
	if resp.Age != nil && *resp.Age < 18 {
		resp.IsUnder18 = true
	}

	var heightCm *int
	var weightKg *float64
	var sex, consentVersion *string
	var weekdaysRaw, limitationsRaw, healthFlagsRaw []byte
	var clearanceAck int
	var consentAt, onboardingCompletedAt *time.Time

	err := db.QueryRow(ctx,
		`SELECT height_cm, weight_kg, sex, primary_goal, experience, training_weekdays,
		        session_minutes, equipment, limitations, health_flags, clearance_ack,
		        units, consent_version, consent_at, onboarding_completed_at
		 FROM user_profiles WHERE user_id = $1`, userID).
		Scan(&heightCm, &weightKg, &sex, &resp.PrimaryGoal, &resp.Experience, &weekdaysRaw,
			&resp.SessionMinutes, &resp.Equipment, &limitationsRaw, &healthFlagsRaw, &clearanceAck,
			&resp.Units, &consentVersion, &consentAt, &onboardingCompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return resp, nil
	}
	if err != nil {
		return UserProfileResponse{}, err
	}

	resp.HeightCm = heightCm
	resp.WeightKg = weightKg
	resp.Sex = sex
	resp.ClearanceAck = clearanceAck != 0
	resp.ConsentVersion = consentVersion
	if consentAt != nil {
		s := consentAt.UTC().Format(time.RFC3339)
		resp.ConsentAt = &s
	}
	if onboardingCompletedAt != nil {
		s := onboardingCompletedAt.UTC().Format(time.RFC3339)
		resp.OnboardingCompletedAt = &s
	}
	if len(weekdaysRaw) > 0 {
		_ = json.Unmarshal(weekdaysRaw, &resp.TrainingWeekdays)
	}
	if len(limitationsRaw) > 0 {
		_ = json.Unmarshal(limitationsRaw, &resp.Limitations)
	}
	if len(healthFlagsRaw) > 0 {
		_ = json.Unmarshal(healthFlagsRaw, &resp.HealthFlags)
	}
	if resp.TrainingWeekdays == nil {
		resp.TrainingWeekdays = []int{}
	}
	if resp.Limitations == nil {
		resp.Limitations = []string{}
	}
	if resp.HealthFlags == nil {
		resp.HealthFlags = []string{}
	}

	return resp, nil
}

func (s *Server) handleGetUserProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	resp, err := loadUserProfile(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load user profile")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handlePostConsent(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req postConsentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	version := strings.TrimSpace(req.ConsentVersion)
	if version == "" || len(version) > 20 {
		writeError(w, http.StatusBadRequest, "consent_version must be between 1 and 20 characters")
		return
	}

	now := time.Now().UTC()
	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO user_profiles (user_id, consent_version, consent_at)
		 VALUES ($1, $2, $3)
		 ON DUPLICATE KEY UPDATE consent_version = $2, consent_at = $3, updated_at = now()`,
		userID, version, now); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record consent")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"consent_version": version,
		"consent_at":      now.Format(time.RFC3339),
	})
}

func (s *Server) handlePutUserProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req putUserProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var existingDOB *time.Time
	_ = s.pool.QueryRow(r.Context(), `SELECT date_of_birth FROM users WHERE id = $1`, userID).Scan(&existingDOB)

	parsedDOB, _, err := validateUserProfileInput(req, existingDOB, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Reject health data before consent is recorded
	healthFlags, _ := validateStringSliceEnum(req.HealthFlags, validHealthFlagTags, "health_flags")
	hasHealthInput := len(healthFlags) > 0 || (req.ClearanceAck != nil && *req.ClearanceAck)
	if hasHealthInput {
		var consentVersion *string
		var consentAt *time.Time
		_ = s.pool.QueryRow(r.Context(),
			`SELECT consent_version, consent_at FROM user_profiles WHERE user_id = $1`, userID).
			Scan(&consentVersion, &consentAt)
		if consentVersion == nil || *consentVersion == "" || consentAt == nil {
			writeError(w, http.StatusBadRequest, "consent must be recorded before submitting health data")
			return
		}
	}

	// Update optional user-level DOB/timezone
	if parsedDOB != nil || (req.Timezone != nil && strings.TrimSpace(*req.Timezone) != "") {
		var tzParam *string
		if req.Timezone != nil && strings.TrimSpace(*req.Timezone) != "" {
			tz := strings.TrimSpace(*req.Timezone)
			tzParam = &tz
		}
		if _, err := s.pool.Exec(r.Context(),
			`UPDATE users SET date_of_birth = COALESCE($2, date_of_birth), timezone = COALESCE($3, timezone), updated_at = now() WHERE id = $1`,
			userID, parsedDOB, tzParam); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update user metadata")
			return
		}
	}

	// Merge with existing profile or defaults
	current, err := loadUserProfile(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}

	heightCm := current.HeightCm
	if req.HeightCm != nil {
		heightCm = req.HeightCm
	}
	weightKg := current.WeightKg
	if req.WeightKg != nil {
		weightKg = req.WeightKg
	}
	sex := current.Sex
	if req.Sex != nil && strings.TrimSpace(*req.Sex) != "" {
		v := strings.ToLower(strings.TrimSpace(*req.Sex))
		sex = &v
	}
	primaryGoal := current.PrimaryGoal
	if req.PrimaryGoal != nil {
		primaryGoal = strings.ToLower(strings.TrimSpace(*req.PrimaryGoal))
	}
	experience := current.Experience
	if req.Experience != nil {
		experience = strings.ToLower(strings.TrimSpace(*req.Experience))
	}
	weekdays := current.TrainingWeekdays
	if req.TrainingWeekdays != nil {
		weekdays, _ = validateWeekdays(req.TrainingWeekdays)
	}
	sessionMinutes := current.SessionMinutes
	if req.SessionMinutes != nil {
		sessionMinutes = *req.SessionMinutes
	}
	equipment := current.Equipment
	if req.Equipment != nil {
		equipment = strings.ToLower(strings.TrimSpace(*req.Equipment))
	}
	limitations := current.Limitations
	if req.Limitations != nil {
		limitations, _ = validateStringSliceEnum(req.Limitations, validLimitationTags, "limitations")
	}
	effectiveHealthFlags := current.HealthFlags
	if req.HealthFlags != nil {
		effectiveHealthFlags = healthFlags
	}
	clearanceAck := current.ClearanceAck
	if req.ClearanceAck != nil {
		clearanceAck = *req.ClearanceAck
	}
	units := current.Units
	if req.Units != nil {
		units = strings.ToLower(strings.TrimSpace(*req.Units))
	}

	weekdaysJSON, _ := json.Marshal(weekdays)
	limitationsJSON, _ := json.Marshal(limitations)
	healthFlagsJSON, _ := json.Marshal(effectiveHealthFlags)

	clearanceInt := 0
	if clearanceAck {
		clearanceInt = 1
	}

	var onboardingCompletedAt *time.Time
	if req.OnboardingCompleted != nil && *req.OnboardingCompleted {
		now := time.Now().UTC()
		onboardingCompletedAt = &now
	}

	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO user_profiles (
		   user_id, height_cm, weight_kg, sex, primary_goal, experience,
		   training_weekdays, session_minutes, equipment, limitations,
		   health_flags, clearance_ack, units, onboarding_completed_at
		 ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		 ON DUPLICATE KEY UPDATE
		   height_cm = $2, weight_kg = $3, sex = $4, primary_goal = $5,
		   experience = $6, training_weekdays = $7, session_minutes = $8,
		   equipment = $9, limitations = $10, health_flags = $11,
		   clearance_ack = $12, units = $13,
		   onboarding_completed_at = COALESCE(onboarding_completed_at, $14),
		   updated_at = now()`,
		userID, heightCm, weightKg, sex, primaryGoal, experience,
		string(weekdaysJSON), sessionMinutes, equipment, string(limitationsJSON),
		string(healthFlagsJSON), clearanceInt, units, onboardingCompletedAt); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save user profile")
		return
	}

	updated, err := loadUserProfile(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload user profile")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
