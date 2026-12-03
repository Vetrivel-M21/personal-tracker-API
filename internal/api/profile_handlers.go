package api

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// meResponse is the shape returned for the caller's own profile, from
// signup, login, and GET /api/me.
type meResponse struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	XP             int    `json:"xp"`
	Level          int    `json:"level"`
	XPIntoLevel    int    `json:"xp_into_level"`
	XPForNextLevel int    `json:"xp_for_next_level"`
	// HasPassword is false for a Google-only account (its password_hash is a
	// random value it can never know) - lets the frontend hide/replace the
	// "Change Password" UI for that account instead of it just failing.
	HasPassword bool `json:"has_password"`
	// DateOfBirth (ISO YYYY-MM-DD) and Age are both null until the user sets
	// a birth date - Age is computed from DateOfBirth on every read rather
	// than stored, so it never goes stale.
	DateOfBirth *string `json:"date_of_birth"`
	Age         *int    `json:"age"`
	// ProfilePrivate hides this account from Community/Leaderboard for
	// everyone but itself; HideHabits keeps the profile visible but omits
	// the habit list from handleUserHabitsSummary for everyone else.
	ProfilePrivate bool   `json:"profile_private"`
	HideHabits     bool   `json:"hide_habits"`
	CreatedAt      string `json:"created_at"`

	// Location fields
	Area            *string `json:"area"`
	District        *string `json:"district"`
	State           *string `json:"state"`
	CountryCode     *string `json:"country_code"`
	Region          *string `json:"region"`
	City            *string `json:"city"`
	LocationVisible bool    `json:"location_visible"`

	// Referral & Roles
	ReferralCode        string `json:"referral_code"`
	IsAdmin             bool   `json:"is_admin"`
	NeedsProfileSetup   bool   `json:"needs_profile_setup"`
	ArenaWaitlist       bool   `json:"arena_waitlist"`
	Timezone            string `json:"timezone"`
	OnboardingCompleted bool   `json:"onboarding_completed"`
	HasActivePlan       bool   `json:"has_active_plan"`
}

func loadOnboardingFlags(ctx context.Context, db dbExecutor, userID string) (onboardingCompleted bool, hasActivePlan bool) {
	_ = db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_profiles WHERE user_id = $1 AND onboarding_completed_at IS NOT NULL)`,
		userID).Scan(&onboardingCompleted)
	_ = db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM workout_splits WHERE user_id = $1 AND is_active = true)`,
		userID).Scan(&hasActivePlan)
	return onboardingCompleted, hasActivePlan
}

// formatDOBAndAge converts a nullable birth date into the (date_of_birth,
// age) pair every meResponse-building handler needs.
func formatDOBAndAge(dob *time.Time) (*string, *int) {
	if dob == nil {
		return nil, nil
	}
	formatted := dob.Format("2006-01-02")
	age := ageFromDOB(*dob, time.Now())
	return &formatted, &age
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var username, displayName string
	var xp int
	var hasPassword, profilePrivate, hideHabits, isAdmin, locationVisible, needsProfileSetup, arenaWaitlist bool
	var dob *time.Time
	var createdAt time.Time
	var area, district, state, countryCode, region, city *string
	var referralCode, timezone string
	err := s.pool.QueryRow(r.Context(),
		`SELECT username, display_name, xp, has_password, date_of_birth, profile_private, hide_habits, created_at,
		        area, district, state, country_code, region, city, location_visible, referral_code, is_admin, needs_profile_setup, arena_waitlist, timezone
		 FROM users WHERE id = $1`, userID).
		Scan(&username, &displayName, &xp, &hasPassword, &dob, &profilePrivate, &hideHabits, &createdAt,
			&area, &district, &state, &countryCode, &region, &city, &locationVisible, &referralCode, &isAdmin, &needsProfileSetup, &arenaWaitlist, &timezone)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}

	dateOfBirth, age := formatDOBAndAge(dob)
	level, xpIntoLevel, xpForNextLevel := levelFromXP(xp)
	onboardingCompleted, hasActivePlan := loadOnboardingFlags(r.Context(), s.pool, userID)
	writeJSON(w, http.StatusOK, meResponse{
		ID: userID, Username: username, DisplayName: displayName, XP: xp,
		Level: level, XPIntoLevel: xpIntoLevel, XPForNextLevel: xpForNextLevel,
		HasPassword: hasPassword,
		DateOfBirth: dateOfBirth, Age: age,
		ProfilePrivate: profilePrivate, HideHabits: hideHabits,
		CreatedAt: createdAt.Format(time.RFC3339),
		Area: area, District: district, State: state,
		CountryCode: countryCode, Region: region, City: city, LocationVisible: locationVisible,
		ReferralCode: referralCode, IsAdmin: isAdmin, NeedsProfileSetup: needsProfileSetup,
		ArenaWaitlist: arenaWaitlist, Timezone: timezone,
		OnboardingCompleted: onboardingCompleted, HasActivePlan: hasActivePlan,
	})
}

type updateMeRequest struct {
	Username    *string `json:"username"`
	DisplayName string  `json:"display_name"`
	// DateOfBirth (ISO YYYY-MM-DD), ProfilePrivate, and HideHabits are all
	// optional - nil means "don't change".
	DateOfBirth    *string `json:"date_of_birth"`
	ProfilePrivate *bool   `json:"profile_private"`
	HideHabits     *bool   `json:"hide_habits"`

	// Location fields
	Area            *string `json:"area"`
	District        *string `json:"district"`
	State           *string `json:"state"`
	CountryCode     *string `json:"country_code"`
	Region          *string `json:"region"`
	City            *string `json:"city"`
	LocationVisible *bool   `json:"location_visible"`
	Timezone        *string `json:"timezone"`
}

func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req updateMeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var usernameParam *string
	if req.Username != nil {
		trimmedUser := strings.TrimSpace(*req.Username)
		if err := validateUsername(trimmedUser); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		var conflictID string
		if err := s.pool.QueryRow(r.Context(),
			`SELECT id FROM users WHERE lower(username) = lower($1) AND id <> $2`,
			trimmedUser, userID).Scan(&conflictID); err == nil {
			writeError(w, http.StatusConflict, "username is already taken")
			return
		}
		usernameParam = &trimmedUser
	}

	var displayName *string
	if strings.TrimSpace(req.DisplayName) != "" {
		if err := validateDisplayName(req.DisplayName); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		trimmed := strings.TrimSpace(req.DisplayName)
		displayName = &trimmed
	}

	var dobParam *time.Time
	if req.DateOfBirth != nil {
		parsed, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			writeError(w, http.StatusBadRequest, "please enter a valid date of birth")
			return
		}
		if err := validateDateOfBirth(parsed); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		dobParam = &parsed
	}

	var countryCodeParam, regionParam, cityParam *string
	if req.CountryCode != nil {
		cc, err := validateCountryCode(*req.CountryCode)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		countryCodeParam = &cc
	}
	if req.Region != nil {
		reg, err := validateLocationPart(*req.Region, "region")
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		regionParam = &reg
	}
	if req.City != nil {
		ct, err := validateLocationPart(*req.City, "city")
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		cityParam = &ct
	}

	// Load existing global location fields when any location component changes so
	// city_key is always computed from the full (country_code, region, city) tuple.
	var cityKeyParam *string
	if countryCodeParam != nil || regionParam != nil || cityParam != nil {
		var curCC, curReg, curCity *string
		if err := s.pool.QueryRow(r.Context(),
			`SELECT country_code, region, city FROM users WHERE id = $1`, userID).
			Scan(&curCC, &curReg, &curCity); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update profile")
			return
		}
		effCC := curCC
		if countryCodeParam != nil {
			effCC = countryCodeParam
		}
		effReg := curReg
		if regionParam != nil {
			effReg = regionParam
		}
		effCity := curCity
		if cityParam != nil {
			effCity = cityParam
		}
		cityKeyParam = computeCityKey(effCC, effReg, effCity)
	}

	var timezoneParam *string
	if req.Timezone != nil {
		tz := strings.TrimSpace(*req.Timezone)
		if tz == "" {
			tz = "UTC"
		}
		if _, err := time.LoadLocation(tz); err != nil {
			writeError(w, http.StatusBadRequest, "invalid IANA timezone")
			return
		}
		timezoneParam = &tz
	}

	var xp int
	var hasPassword, profilePrivate, hideHabits, isAdmin, locationVisible, needsProfileSetup, arenaWaitlist bool
	var dob *time.Time
	var createdAt time.Time
	var area, district, state, countryCode, region, city *string
	var referralCode, timezone string
	var currentUsername, currentDisplayName string
	_, err := s.pool.Exec(r.Context(),
		`UPDATE users SET username = COALESCE($14, username),
		   display_name = COALESCE($2, display_name), date_of_birth = COALESCE($3, date_of_birth),
		   profile_private = COALESCE($4, profile_private), hide_habits = COALESCE($5, hide_habits),
		   area = COALESCE($6, area), district = COALESCE($7, district), state = COALESCE($8, state),
		   country_code = COALESCE($9, country_code), region = COALESCE($10, region), city = COALESCE($11, city),
		   city_key = COALESCE($12, city_key), location_visible = COALESCE($13, location_visible),
		   timezone = COALESCE($15, timezone),
		   needs_profile_setup = CASE WHEN $2 IS NOT NULL THEN false ELSE needs_profile_setup END,
		   updated_at = now()
		 WHERE id = $1`,
		userID, displayName, dobParam, req.ProfilePrivate, req.HideHabits,
		req.Area, req.District, req.State,
		countryCodeParam, regionParam, cityParam, cityKeyParam, req.LocationVisible, usernameParam, timezoneParam)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}

	err = s.pool.QueryRow(r.Context(),
		`SELECT username, display_name, xp, has_password, date_of_birth, profile_private, hide_habits, created_at,
		        area, district, state, country_code, region, city, location_visible, referral_code, is_admin, needs_profile_setup, arena_waitlist, timezone
		 FROM users WHERE id = $1`, userID).
		Scan(&currentUsername, &currentDisplayName, &xp, &hasPassword, &dob, &profilePrivate, &hideHabits, &createdAt,
			&area, &district, &state, &countryCode, &region, &city, &locationVisible, &referralCode, &isAdmin, &needsProfileSetup, &arenaWaitlist, &timezone)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}

	dateOfBirth, age := formatDOBAndAge(dob)
	level, xpIntoLevel, xpForNextLevel := levelFromXP(xp)
	onboardingCompleted, hasActivePlan := loadOnboardingFlags(r.Context(), s.pool, userID)
	writeJSON(w, http.StatusOK, meResponse{
		ID: userID, Username: currentUsername, DisplayName: currentDisplayName, XP: xp,
		Level: level, XPIntoLevel: xpIntoLevel, XPForNextLevel: xpForNextLevel,
		HasPassword: hasPassword,
		DateOfBirth: dateOfBirth, Age: age,
		ProfilePrivate: profilePrivate, HideHabits: hideHabits,
		CreatedAt: createdAt.Format(time.RFC3339),
		Area: area, District: district, State: state,
		CountryCode: countryCode, Region: region, City: city, LocationVisible: locationVisible,
		ReferralCode: referralCode, IsAdmin: isAdmin, NeedsProfileSetup: needsProfileSetup,
		ArenaWaitlist: arenaWaitlist, Timezone: timezone,
		OnboardingCompleted: onboardingCompleted, HasActivePlan: hasActivePlan,
	})
}

type updatePreferencesRequest struct {
	ArenaWaitlist *bool `json:"arena_waitlist"`
}

// handleUpdatePreferences updates user-level opt-in preferences (e.g., arena_waitlist).
func (s *Server) handleUpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req updatePreferencesRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ArenaWaitlist == nil {
		writeError(w, http.StatusBadRequest, "arena_waitlist is required")
		return
	}

	if _, err := s.pool.Exec(r.Context(),
		`UPDATE users SET arena_waitlist = $2, updated_at = now() WHERE id = $1`,
		userID, *req.ArenaWaitlist); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update preferences")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{
		"arena_waitlist": *req.ArenaWaitlist,
	})
}

type deleteAccountRequest struct {
	Password string `json:"password"`
}

// handleDeleteAccount permanently deletes the caller's account. Every
// user-owned table (habits, daily_progress, streak_shields, sessions,
// workout_splits and everything under them) has ON DELETE CASCADE back to
// users, so a single DELETE here removes all of it. A password account must
// confirm its current password; a Google-only account (has_password =
// false) has no password to check, so the frontend enforces a "type DELETE
// to confirm" safeguard instead.
func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req deleteAccountRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var hash string
	var hasPassword bool
	if err := s.pool.QueryRow(r.Context(),
		`SELECT password_hash, has_password FROM users WHERE id = $1`, userID).Scan(&hash, &hasPassword); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete account")
		return
	}
	if hasPassword && !verifyPassword(hash, req.Password) {
		writeError(w, http.StatusUnauthorized, "password is incorrect")
		return
	}

	if _, err := s.pool.Exec(r.Context(), `DELETE FROM users WHERE id = $1`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete account")
		return
	}

	clearAuthCookies(w)
	writeJSON(w, http.StatusNoContent, nil)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req changePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validatePassword(req.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var hash string
	if err := s.pool.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}
	if !verifyPassword(hash, req.CurrentPassword) {
		writeError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}

	newHash, err := hashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}
	if _, err := s.pool.Exec(r.Context(),
		`UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, userID, newHash); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}
