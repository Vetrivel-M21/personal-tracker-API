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

	"github.com/google/uuid"
)

const (
	maxRepsAllowed          = 5000
	maxAttemptsPerHour      = 15
	defaultLeaderboardLimit = 50
	maxLeaderboardLimit     = 100
)

// Attempt represents a max-rep challenge attempt.
type Attempt struct {
	ID                 string  `json:"id"`
	UserID             string  `json:"user_id"`
	Exercise           string  `json:"exercise"`
	Reps               int     `json:"reps"`
	ProofType          string  `json:"proof_type"`
	VideoURL           *string `json:"video_url,omitempty"`
	Status             string  `json:"status"`
	CreatedAt          string  `json:"created_at"`
	VerifiedAt         *string `json:"verified_at,omitempty"`
	VerifiedBy         *string `json:"verified_by,omitempty"`
	ReviewNotes        *string `json:"review_notes,omitempty"`
	SessionDurationSec *int    `json:"session_duration_sec,omitempty"`
	HalfRepsRejected   int     `json:"half_reps_rejected"`
	AvgRepDurationMs   *int    `json:"avg_rep_duration_ms,omitempty"`
	MinRepDurationMs   *int    `json:"min_rep_duration_ms,omitempty"`
	EngineVersion      *string `json:"engine_version,omitempty"`
	FlaggedReason      *string `json:"flagged_reason,omitempty"`
	ReportCount        int     `json:"report_count,omitempty"`
	DisplayName        string  `json:"display_name,omitempty"`
	Username           string  `json:"username,omitempty"`
	Area               *string `json:"area,omitempty"`
	District           *string `json:"district,omitempty"`
	State              *string `json:"state,omitempty"`
	CountryCode        *string `json:"country_code,omitempty"`
	Region             *string `json:"region,omitempty"`
	City               *string `json:"city,omitempty"`
	ArenaBanned        bool    `json:"arena_banned,omitempty"`
}

type submitAttemptRequest struct {
	Exercise           string  `json:"exercise"`
	Reps               int     `json:"reps"`
	ProofType          string  `json:"proof_type"`
	VideoURL           *string `json:"video_url"`
	SessionDurationSec *int    `json:"session_duration_sec"`
	HalfRepsRejected   int     `json:"half_reps_rejected"`
	AvgRepDurationMs   *int    `json:"avg_rep_duration_ms"`
	MinRepDurationMs   *int    `json:"min_rep_duration_ms"`
	EngineVersion      *string `json:"engine_version"`
	RepDurations       []int   `json:"rep_durations"`
}

type reviewAttemptRequest struct {
	Status      string  `json:"status"`
	ReviewNotes *string `json:"review_notes"`
}

// LeaderboardEntry represents a ranked competitor in the challenge leaderboard.
type LeaderboardEntry struct {
	Rank        int     `json:"rank"`
	UserID      string  `json:"user_id"`
	AttemptID   string  `json:"attempt_id,omitempty"`
	DisplayName string  `json:"display_name"`
	Username    string  `json:"username"`
	Area        *string `json:"area"`
	District    *string `json:"district"`
	State       *string `json:"state"`
	CountryCode *string `json:"country_code,omitempty"`
	Region      *string `json:"region,omitempty"`
	City        *string `json:"city,omitempty"`
	BestReps    int     `json:"best_reps"`
}

// LeaderboardResponse holds the paginated leaderboard and the caller's rank.
type LeaderboardResponse struct {
	Exercise               string             `json:"exercise"`
	Scope                  string             `json:"scope"`
	Period                 string             `json:"period"`
	Total                  int                `json:"total"`
	BoardReady             bool               `json:"board_ready"`
	CompetitorCount        int                `json:"competitor_count"`
	MinCompetitorsRequired int                `json:"min_competitors_required"`
	Page                   int                `json:"page"`
	PageSize               int                `json:"page_size"`
	Limit                  int                `json:"limit"`
	Offset                 int                `json:"offset"`
	Entries                []LeaderboardEntry `json:"entries"`
	MyRank                 *LeaderboardEntry  `json:"my_rank,omitempty"`
}

type leaderboardParams struct {
	Exercise    string
	Scope       string
	Period      string
	Area        *string
	District    *string
	State       *string
	CountryCode *string
	Region      *string
	City        *string
	CityKey     *string
	Since       *time.Time
	Page        int
	PageSize    int
	Limit       int
	Offset      int
}

// ReferralStatsResponse represents the invite summary for the caller.
type ReferralStatsResponse struct {
	ReferralCode           string `json:"referral_code"`
	InviteCount            int    `json:"invite_count"`
	VerifiedInvitesCount   int    `json:"verified_invites_count"`
	ActiveCompetitorsCount int    `json:"active_competitors_count"`
}

// validateAttemptInput enforces domain rules for rep counts, exercise type, and proof.
func validateAttemptInput(exercise string, reps int, proofType string) error {
	if exercise != "pushup" && exercise != "pullup" {
		return errors.New("exercise must be 'pushup' or 'pullup'")
	}
	if reps < 1 || reps > maxRepsAllowed {
		return fmt.Errorf("reps must be between 1 and %d", maxRepsAllowed)
	}
	if proofType != "manual" && proofType != "video" && proofType != "ai_count" {
		return errors.New("proof_type must be 'manual', 'video', or 'ai_count'")
	}
	return nil
}

func (s *Server) attemptHourlyLimit() int {
	if s.cfg != nil && s.cfg.ArenaMaxAttemptsPerHour > 0 {
		return s.cfg.ArenaMaxAttemptsPerHour
	}
	return maxAttemptsPerHour
}

func (s *Server) minCompetitorsForScope(scope string) int {
	if isGlobalLeaderboardScope(scope) {
		return 0
	}
	if s.cfg != nil && s.cfg.ArenaMinCompetitorsPerRegion > 0 {
		return s.cfg.ArenaMinCompetitorsPerRegion
	}
	return 5
}

func sanitizeRepDurations(durations []int) *string {
	if len(durations) == 0 {
		return nil
	}
	if len(durations) > 300 {
		durations = durations[:300]
	}
	raw, err := json.Marshal(durations)
	if err != nil || len(raw) > maxRepDurationsJSON {
		return nil
	}
	s := string(raw)
	return &s
}

// handleSubmitAttempt records a user's max-rep push-up or pull-up attempt.
func (s *Server) handleSubmitAttempt(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	if banned, reason := s.isUserArenaBanned(r.Context(), userID); banned {
		writeErrorWithCode(w, http.StatusForbidden, "ARENA_BANNED", reason)
		return
	}

	var req submitAttemptRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	exercise := strings.ToLower(strings.TrimSpace(req.Exercise))
	proofType := strings.ToLower(strings.TrimSpace(req.ProofType))

	if err := validateAttemptInput(exercise, req.Reps, proofType); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	videoURL, err := validateVideoURL(req.VideoURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if proofType == "video" && videoURL == nil {
		writeError(w, http.StatusBadRequest, "video_url is required when proof_type is 'video'")
		return
	}

	if req.HalfRepsRejected < 0 {
		req.HalfRepsRejected = 0
	}
	if req.SessionDurationSec != nil && *req.SessionDurationSec < 0 {
		zero := 0
		req.SessionDurationSec = &zero
	}
	var engineVer *string
	if req.EngineVersion != nil {
		v := stripControlAndTrim(*req.EngineVersion)
		if len(v) > 16 {
			v = v[:16]
		}
		if v != "" {
			engineVer = &v
		}
	}

	if s.limiter != nil {
		allowed, _ := s.limiter.Allow("attempt:user:"+userID, s.attemptHourlyLimit(), time.Hour)
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "too many attempt submissions, please try again later")
			return
		}
	}

	repDurationsJSON := sanitizeRepDurations(req.RepDurations)
	flaggedReason := evaluateAttemptAnomaly(req, exercise, proofType)

	attemptID := uuid.New().String()
	now := time.Now().UTC()

	query := `INSERT INTO max_rep_attempts (
	            id, user_id, exercise, reps, proof_type, video_url, status, created_at,
	            session_duration_sec, half_reps_rejected, avg_rep_duration_ms, min_rep_duration_ms,
	            engine_version, rep_durations_json, flagged_reason
	          ) VALUES (?, ?, ?, ?, ?, ?, 'pending', ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = s.pool.Exec(r.Context(), query,
		attemptID, userID, exercise, req.Reps, proofType, videoURL, now,
		req.SessionDurationSec, req.HalfRepsRejected, req.AvgRepDurationMs, req.MinRepDurationMs,
		engineVer, repDurationsJSON, flaggedReason)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to submit attempt")
		return
	}

	// Record growth event asynchronously for telemetry
	_ = s.RecordEvent(r.Context(), CreateGrowthEventInput{
		UserID:    &userID,
		EventName: "attempt_submitted",
		Metadata: map[string]any{
			"attempt_id": attemptID,
			"exercise":   exercise,
			"reps":       req.Reps,
			"proof_type": proofType,
			"flagged":    flaggedReason != nil,
		},
	})

	writeJSON(w, http.StatusCreated, Attempt{
		ID:                 attemptID,
		UserID:             userID,
		Exercise:           exercise,
		Reps:               req.Reps,
		ProofType:          proofType,
		VideoURL:           videoURL,
		Status:             "pending",
		CreatedAt:          now.Format(time.RFC3339),
		SessionDurationSec: req.SessionDurationSec,
		HalfRepsRejected:   req.HalfRepsRejected,
		AvgRepDurationMs:   req.AvgRepDurationMs,
		MinRepDurationMs:   req.MinRepDurationMs,
		EngineVersion:      engineVer,
		FlaggedReason:      flaggedReason,
	})
}

// handleListMyAttempts returns all attempts submitted by the caller.
func (s *Server) handleListMyAttempts(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	exercise := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("exercise")))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	limit := parseIntOrDefault(r.URL.Query().Get("limit"), defaultLeaderboardLimit, 1, maxLeaderboardLimit)
	offset := parseIntOrDefault(r.URL.Query().Get("offset"), 0, 0, 100000)

	query := `SELECT id, user_id, exercise, reps, proof_type, video_url, status, created_at,
	                 verified_at, verified_by, review_notes,
	                 session_duration_sec, half_reps_rejected, avg_rep_duration_ms,
	                 min_rep_duration_ms, engine_version, flagged_reason
	          FROM max_rep_attempts
	          WHERE user_id = ?
	            AND (? = '' OR exercise = ?)
	            AND (? = '' OR status = ?)
	          ORDER BY created_at DESC
	          LIMIT ? OFFSET ?`

	rows, err := s.pool.Query(r.Context(), query, userID, exercise, exercise, status, status, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list attempts")
		return
	}
	defer rows.Close()

	attempts, err := scanUserAttempts(rows)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to scan attempt")
		return
	}

	writeJSON(w, http.StatusOK, attempts)
}

func scanUserAttempts(rows *sql.Rows) ([]Attempt, error) {
	attempts := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		var createdAt time.Time
		var verifiedAt *time.Time
		var verifiedBy *string
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &verifiedBy, &a.ReviewNotes,
			&a.SessionDurationSec, &a.HalfRepsRejected, &a.AvgRepDurationMs,
			&a.MinRepDurationMs, &a.EngineVersion, &a.FlaggedReason,
		); err != nil {
			return nil, err
		}
		a.CreatedAt = createdAt.Format(time.RFC3339)
		if verifiedAt != nil {
			v := verifiedAt.Format(time.RFC3339)
			a.VerifiedAt = &v
		}
		a.VerifiedBy = verifiedBy
		attempts = append(attempts, a)
	}
	return attempts, nil
}

// isUserAdmin reports whether the caller has administrator privileges.
func (s *Server) isUserAdmin(ctx context.Context, userID string) (bool, error) {
	if s.pool == nil || userID == "" {
		return false, nil
	}
	var isAdmin bool
	err := s.pool.QueryRow(ctx, `SELECT is_admin FROM users WHERE id = ?`, userID).Scan(&isAdmin)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return isAdmin, nil
}

// handleAdminListPendingAttempts lists attempts awaiting or matching admin review filters.
func (s *Server) handleAdminListPendingAttempts(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), userID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	exercise := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("exercise")))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "verified" && status != "rejected" && status != "all" {
		writeError(w, http.StatusBadRequest, "status must be 'pending', 'verified', 'rejected', or 'all'")
		return
	}
	flaggedOnly := parseEnvFlagString(r.URL.Query().Get("flagged_only"))
	limit := parseIntOrDefault(r.URL.Query().Get("limit"), defaultLeaderboardLimit, 1, maxLeaderboardLimit)
	offset := parseIntOrDefault(r.URL.Query().Get("offset"), 0, 0, 100000)

	query := `SELECT m.id, m.user_id, m.exercise, m.reps, m.proof_type, m.video_url, m.status,
	                 m.created_at, m.verified_at, m.verified_by, m.review_notes,
	                 m.session_duration_sec, m.half_reps_rejected, m.avg_rep_duration_ms,
	                 m.min_rep_duration_ms, m.engine_version, m.flagged_reason,
	                 (SELECT COUNT(*) FROM attempt_reports ar WHERE ar.attempt_id = m.id AND ar.status = 'open') AS report_count,
	                 u.display_name, u.username, u.area, u.district, u.state,
	                 u.country_code, u.region, u.city, u.arena_banned
	          FROM max_rep_attempts m
	          JOIN users u ON u.id = m.user_id
	          WHERE (? = 'all' OR m.status = ?)
	            AND (? = '' OR m.exercise = ?)
	            AND (? = false OR m.flagged_reason IS NOT NULL)
	          ORDER BY (m.flagged_reason IS NOT NULL) DESC, report_count DESC, m.created_at ASC
	          LIMIT ? OFFSET ?`

	rows, err := s.pool.Query(r.Context(), query, status, status, exercise, exercise, flaggedOnly, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load pending attempts")
		return
	}
	defer rows.Close()

	attempts, err := scanAdminPendingAttempts(rows)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to scan attempt")
		return
	}

	writeJSON(w, http.StatusOK, attempts)
}

func parseEnvFlagString(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "true" || v == "1" || v == "yes"
}

func scanAdminPendingAttempts(rows *sql.Rows) ([]Attempt, error) {
	attempts := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		var createdAt time.Time
		var verifiedAt *time.Time
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &a.VerifiedBy, &a.ReviewNotes,
			&a.SessionDurationSec, &a.HalfRepsRejected, &a.AvgRepDurationMs,
			&a.MinRepDurationMs, &a.EngineVersion, &a.FlaggedReason, &a.ReportCount,
			&a.DisplayName, &a.Username, &a.Area, &a.District, &a.State,
			&a.CountryCode, &a.Region, &a.City, &a.ArenaBanned,
		); err != nil {
			return nil, err
		}
		a.CreatedAt = createdAt.Format(time.RFC3339)
		if verifiedAt != nil {
			v := verifiedAt.Format(time.RFC3339)
			a.VerifiedAt = &v
		}
		attempts = append(attempts, a)
	}
	return attempts, nil
}

// handleAdminReviewAttempt allows an admin to verify or reject an attempt.
func (s *Server) handleAdminReviewAttempt(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), userID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	attemptID := r.PathValue("id")
	if attemptID == "" {
		writeError(w, http.StatusBadRequest, "attempt id is required")
		return
	}

	var req reviewAttemptRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "verified" && status != "rejected" {
		writeError(w, http.StatusBadRequest, "status must be 'verified' or 'rejected'")
		return
	}

	var notesPtr *string
	if req.ReviewNotes != nil {
		cleaned := stripControlAndTrim(*req.ReviewNotes)
		if len([]rune(cleaned)) > 300 {
			writeError(w, http.StatusBadRequest, "review_notes must be 300 characters or fewer")
			return
		}
		if cleaned != "" {
			notesPtr = &cleaned
		}
	}

	now := time.Now().UTC()
	updateQuery := `UPDATE max_rep_attempts
	                SET status = ?, review_notes = ?, verified_at = ?, verified_by = ?
	                WHERE id = ?`
	res, err := s.pool.Exec(r.Context(), updateQuery, status, notesPtr, now, userID, attemptID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update attempt")
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		writeError(w, http.StatusNotFound, "attempt not found")
		return
	}

	// Auto-resolve open reports on rejected attempts so queues stay clean
	if status == "rejected" {
		_, _ = s.pool.Exec(r.Context(),
			`UPDATE attempt_reports
			 SET status = 'resolved', reviewed_by = ?, reviewed_at = ?, review_notes = COALESCE(?, 'Attempt rejected')
			 WHERE attempt_id = ? AND status = 'open'`,
			userID, now, notesPtr, attemptID)
	}

	var a Attempt
	var createdAt time.Time
	var verifiedAt *time.Time
	var verifiedBy *string
	selectQuery := `SELECT id, user_id, exercise, reps, proof_type, video_url, status, created_at,
	                       verified_at, verified_by, review_notes,
	                       session_duration_sec, half_reps_rejected, avg_rep_duration_ms,
	                       min_rep_duration_ms, engine_version, flagged_reason
	                FROM max_rep_attempts WHERE id = ?`
	err = s.pool.QueryRow(r.Context(), selectQuery, attemptID).
		Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &verifiedBy, &a.ReviewNotes,
			&a.SessionDurationSec, &a.HalfRepsRejected, &a.AvgRepDurationMs,
			&a.MinRepDurationMs, &a.EngineVersion, &a.FlaggedReason)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load updated attempt")
		return
	}

	a.CreatedAt = createdAt.Format(time.RFC3339)
	if verifiedAt != nil {
		v := verifiedAt.Format(time.RFC3339)
		a.VerifiedAt = &v
	}
	a.VerifiedBy = verifiedBy

	s.lbCache.invalidateAll()

	_ = s.RecordEvent(r.Context(), CreateGrowthEventInput{
		UserID:    &userID,
		EventName: "attempt_reviewed",
		Metadata: map[string]any{
			"attempt_id": a.ID,
			"target_id":  a.UserID,
			"status":     status,
			"exercise":   a.Exercise,
			"reps":       a.Reps,
		},
	})

	s.notifyAttemptReviewed(a.UserID, a.Exercise, a.Reps, status, a.ReviewNotes)

	writeJSON(w, http.StatusOK, a)
}

// weekStartUTC returns Monday 00:00:00 UTC of the week containing t.
func weekStartUTC(t time.Time) time.Time {
	utc := t.UTC()
	weekday := int(utc.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := utc.AddDate(0, 0, -(weekday - 1))
	return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
}

func isGlobalLeaderboardScope(scope string) bool {
	return scope == "global" || scope == "all"
}

// parseLeaderboardParams extracts and validates all query parameters for the leaderboard.
func parseLeaderboardParams(r *http.Request) (leaderboardParams, error) {
	q := r.URL.Query()
	exercise := strings.ToLower(strings.TrimSpace(q.Get("exercise")))
	if exercise == "" {
		exercise = "pushup"
	}
	if exercise != "pushup" && exercise != "pullup" {
		return leaderboardParams{}, errors.New("exercise must be 'pushup' or 'pullup'")
	}

	scope := strings.ToLower(strings.TrimSpace(q.Get("scope")))
	if scope == "" {
		scope = "global"
	}
	switch scope {
	case "global", "all", "country", "region", "city", "area", "district", "state":
	default:
		return leaderboardParams{}, errors.New("scope must be 'global', 'country', 'region', 'city', 'area', 'district', 'state', or 'all'")
	}

	period := strings.ToLower(strings.TrimSpace(q.Get("period")))
	if period == "" {
		period = "all_time"
	}
	if period != "week" && period != "all_time" {
		return leaderboardParams{}, errors.New("period must be 'week' or 'all_time'")
	}

	var sinceParam *time.Time
	if period == "week" {
		startOfWeek := weekStartUTC(time.Now().UTC())
		sinceParam = &startOfWeek
	}

	area := strings.TrimSpace(q.Get("area"))
	district := strings.TrimSpace(q.Get("district"))
	state := strings.TrimSpace(q.Get("state"))

	var areaPtr, districtPtr, statePtr *string
	if area != "" {
		areaPtr = &area
	}
	if district != "" {
		districtPtr = &district
	}
	if state != "" {
		statePtr = &state
	}

	var countryCodePtr, regionPtr, cityPtr *string
	if rawCC := q.Get("country_code"); strings.TrimSpace(rawCC) != "" {
		cc, err := validateCountryCode(rawCC)
		if err != nil {
			return leaderboardParams{}, err
		}
		countryCodePtr = &cc
	}
	if rawReg := q.Get("region"); strings.TrimSpace(rawReg) != "" {
		reg, err := validateLocationPart(rawReg, "region")
		if err != nil {
			return leaderboardParams{}, err
		}
		regionPtr = &reg
	}
	if rawCity := q.Get("city"); strings.TrimSpace(rawCity) != "" {
		ct, err := validateLocationPart(rawCity, "city")
		if err != nil {
			return leaderboardParams{}, err
		}
		cityPtr = &ct
	}

	// Pagination: prefer page/page_size when present, otherwise support limit/offset.
	var limit, offset, page, pageSize int
	if q.Get("page") != "" || q.Get("page_size") != "" {
		page = parseIntOrDefault(q.Get("page"), 1, 1, 10000)
		pageSize = parseIntOrDefault(q.Get("page_size"), defaultLeaderboardLimit, 1, maxLeaderboardLimit)
		limit = pageSize
		offset = (page - 1) * pageSize
	} else {
		limit = parseIntOrDefault(q.Get("limit"), defaultLeaderboardLimit, 1, maxLeaderboardLimit)
		offset = parseIntOrDefault(q.Get("offset"), 0, 0, 100000)
		pageSize = limit
		page = (offset / limit) + 1
	}

	return leaderboardParams{
		Exercise:    exercise,
		Scope:       scope,
		Period:      period,
		Area:        areaPtr,
		District:    districtPtr,
		State:       statePtr,
		CountryCode: countryCodePtr,
		Region:      regionPtr,
		City:        cityPtr,
		CityKey:     computeCityKey(countryCodePtr, regionPtr, cityPtr),
		Since:       sinceParam,
		Page:        page,
		PageSize:    pageSize,
		Limit:       limit,
		Offset:      offset,
	}, nil
}

type resolvedLeaderboardScope struct {
	State       *string
	District    *string
	Area        *string
	CountryCode *string
	Region      *string
	CityKey     *string
}

func (loc resolvedLeaderboardScope) cacheKey(params leaderboardParams) string {
	val := func(p *string) string {
		if p == nil {
			return ""
		}
		return strings.ToLower(strings.TrimSpace(*p))
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s|%d|%d",
		params.Exercise, params.Scope, params.Period,
		val(loc.State), val(loc.District), val(loc.Area),
		val(loc.CountryCode), val(loc.Region), val(loc.CityKey),
		params.Limit, params.Offset,
	)
}

// resolveLocationScope extracts filtering criteria based on user territory fallback.
func resolveLocationScope(ctx context.Context, pool *DB, userID string, params leaderboardParams) resolvedLeaderboardScope {
	if isGlobalLeaderboardScope(params.Scope) {
		return resolvedLeaderboardScope{}
	}

	userArea := params.Area
	userDistrict := params.District
	userState := params.State
	userCC := params.CountryCode
	userRegion := params.Region
	userCity := params.City
	userCityKey := params.CityKey

	needsLegacy := (params.Scope == "area" || params.Scope == "district" || params.Scope == "state") &&
		(userArea == nil || userDistrict == nil || userState == nil)
	needsGlobalLoc := (params.Scope == "country" || params.Scope == "region" || params.Scope == "city") &&
		(userCC == nil || userRegion == nil || userCityKey == nil)

	if (needsLegacy || needsGlobalLoc) && userID != "" && pool != nil {
		var dbArea, dbDistrict, dbState, dbCC, dbRegion, dbCity, dbCityKey *string
		_ = pool.QueryRow(ctx,
			`SELECT area, district, state, country_code, region, city, city_key FROM users WHERE id = ?`, userID).
			Scan(&dbArea, &dbDistrict, &dbState, &dbCC, &dbRegion, &dbCity, &dbCityKey)
		if userArea == nil {
			userArea = dbArea
		}
		if userDistrict == nil {
			userDistrict = dbDistrict
		}
		if userState == nil {
			userState = dbState
		}
		if userCC == nil {
			userCC = dbCC
		}
		if userRegion == nil {
			userRegion = dbRegion
		}
		if userCity == nil {
			userCity = dbCity
		}
		if userCityKey == nil {
			userCityKey = computeCityKey(userCC, userRegion, userCity)
			if userCityKey == nil {
				userCityKey = dbCityKey
			}
		}
	} else if userCityKey == nil && userCity != nil {
		userCityKey = computeCityKey(userCC, userRegion, userCity)
	}

	switch params.Scope {
	case "area":
		return resolvedLeaderboardScope{State: userState, District: userDistrict, Area: userArea}
	case "district":
		return resolvedLeaderboardScope{State: userState, District: userDistrict}
	case "state":
		return resolvedLeaderboardScope{State: userState}
	case "country":
		return resolvedLeaderboardScope{CountryCode: userCC}
	case "region":
		return resolvedLeaderboardScope{CountryCode: userCC, Region: userRegion}
	case "city":
		return resolvedLeaderboardScope{CountryCode: userCC, Region: userRegion, CityKey: userCityKey}
	default:
		return resolvedLeaderboardScope{}
	}
}

// executeLeaderboardQuery executes window-ranked public leaderboard aggregation in MySQL 8.0+.
func executeLeaderboardQuery(ctx context.Context, pool *DB, params leaderboardParams,
	loc resolvedLeaderboardScope) ([]LeaderboardEntry, int, error) {

	if pool == nil {
		return []LeaderboardEntry{}, 0, nil
	}

	requireVisibleLocation := !isGlobalLeaderboardScope(params.Scope)

	query := `WITH best_attempts AS (
	    SELECT
	        m.id AS attempt_id,
	        u.id AS user_id,
	        u.display_name,
	        u.username,
	        CASE WHEN u.location_visible = true THEN u.area ELSE NULL END AS area,
	        CASE WHEN u.location_visible = true THEN u.district ELSE NULL END AS district,
	        CASE WHEN u.location_visible = true THEN u.state ELSE NULL END AS state,
	        CASE WHEN u.location_visible = true THEN u.country_code ELSE NULL END AS country_code,
	        CASE WHEN u.location_visible = true THEN u.region ELSE NULL END AS region,
	        CASE WHEN u.location_visible = true THEN u.city ELSE NULL END AS city,
	        m.reps AS best_reps,
	        m.created_at AS latest_attempt_at,
	        ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY m.reps DESC, m.created_at ASC) AS rn
	    FROM users u
	    JOIN max_rep_attempts m ON m.user_id = u.id
	    WHERE m.status = 'verified'
	      AND m.exercise = ?
	      AND u.profile_private = false
	      AND u.arena_banned = false
	      AND (? = false OR u.location_visible = true)
	      AND (? IS NULL OR m.created_at >= ?)
	      AND (? IS NULL OR lower(u.state) = lower(?))
	      AND (? IS NULL OR lower(u.district) = lower(?))
	      AND (? IS NULL OR lower(u.area) = lower(?))
	      AND (? IS NULL OR u.country_code = ?)
	      AND (? IS NULL OR u.region = ?)
	      AND (? IS NULL OR u.city_key = ?)
	),
	ranked AS (
	    SELECT
	        attempt_id,
	        user_id,
	        display_name,
	        username,
	        area,
	        district,
	        state,
	        country_code,
	        region,
	        city,
	        best_reps,
	        latest_attempt_at,
	        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) AS competitor_rank,
	        COUNT(*) OVER() AS total_count
	    FROM best_attempts
	    WHERE rn = 1
	)
	SELECT
	    competitor_rank,
	    user_id,
	    attempt_id,
	    display_name,
	    username,
	    area,
	    district,
	    state,
	    country_code,
	    region,
	    city,
	    best_reps,
	    total_count
	FROM ranked
	ORDER BY competitor_rank ASC, latest_attempt_at ASC
	LIMIT ? OFFSET ?`

	rows, err := pool.Query(ctx, query,
		params.Exercise,
		requireVisibleLocation,
		params.Since, params.Since,
		loc.State, loc.State,
		loc.District, loc.District,
		loc.Area, loc.Area,
		loc.CountryCode, loc.CountryCode,
		loc.Region, loc.Region,
		loc.CityKey, loc.CityKey,
		params.Limit, params.Offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := make([]LeaderboardEntry, 0)
	total := 0

	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(
			&e.Rank, &e.UserID, &e.AttemptID, &e.DisplayName, &e.Username,
			&e.Area, &e.District, &e.State,
			&e.CountryCode, &e.Region, &e.City,
			&e.BestReps, &total,
		); err != nil {
			return nil, 0, err
		}
		entries = append(entries, e)
	}

	return entries, total, nil
}

// executeCallerRankQuery fetches the caller's rank in the selected leaderboard partition.
func executeCallerRankQuery(ctx context.Context, pool *DB, params leaderboardParams,
	loc resolvedLeaderboardScope, userID string) (*LeaderboardEntry, error) {

	if pool == nil {
		return nil, errors.New("no pool")
	}

	requireVisibleLocation := !isGlobalLeaderboardScope(params.Scope)

	query := `WITH best_attempts AS (
	    SELECT
	        m.id AS attempt_id,
	        u.id AS user_id,
	        u.display_name,
	        u.username,
	        u.area,
	        u.district,
	        u.state,
	        u.country_code,
	        u.region,
	        u.city,
	        m.reps AS best_reps,
	        m.created_at AS latest_attempt_at,
	        ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY m.reps DESC, m.created_at ASC) AS rn
	    FROM users u
	    JOIN max_rep_attempts m ON m.user_id = u.id
	    WHERE m.status = 'verified'
	      AND m.exercise = ?
	      AND (u.profile_private = false OR u.id = ?)
	      AND u.arena_banned = false
	      AND (? = false OR u.location_visible = true)
	      AND (? IS NULL OR m.created_at >= ?)
	      AND (? IS NULL OR lower(u.state) = lower(?))
	      AND (? IS NULL OR lower(u.district) = lower(?))
	      AND (? IS NULL OR lower(u.area) = lower(?))
	      AND (? IS NULL OR u.country_code = ?)
	      AND (? IS NULL OR u.region = ?)
	      AND (? IS NULL OR u.city_key = ?)
	),
	ranked AS (
	    SELECT
	        attempt_id,
	        user_id,
	        display_name,
	        username,
	        area,
	        district,
	        state,
	        country_code,
	        region,
	        city,
	        best_reps,
	        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) AS competitor_rank
	    FROM best_attempts
	    WHERE rn = 1
	)
	SELECT competitor_rank, user_id, attempt_id, display_name, username,
	       area, district, state, country_code, region, city, best_reps
	FROM ranked
	WHERE user_id = ?`

	var myRank LeaderboardEntry
	err := pool.QueryRow(ctx, query,
		params.Exercise,
		userID,
		requireVisibleLocation,
		params.Since, params.Since,
		loc.State, loc.State,
		loc.District, loc.District,
		loc.Area, loc.Area,
		loc.CountryCode, loc.CountryCode,
		loc.Region, loc.Region,
		loc.CityKey, loc.CityKey,
		userID,
	).Scan(
		&myRank.Rank, &myRank.UserID, &myRank.AttemptID, &myRank.DisplayName, &myRank.Username,
		&myRank.Area, &myRank.District, &myRank.State,
		&myRank.CountryCode, &myRank.Region, &myRank.City,
		&myRank.BestReps,
	)
	if err != nil {
		return nil, err
	}
	return &myRank, nil
}

// handleGetChallengeLeaderboard returns ranked verified attempts filtered by scope and period.
func (s *Server) handleGetChallengeLeaderboard(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	params, err := parseLeaderboardParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	loc := resolveLocationScope(r.Context(), s.pool, userID, params)
	cacheKey := loc.cacheKey(params)

	var entries []LeaderboardEntry
	var total int
	var ok bool

	if entries, total, ok = s.lbCache.get(cacheKey); !ok {
		entries, total, err = executeLeaderboardQuery(r.Context(), s.pool, params, loc)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to load leaderboard: %v", err))
			return
		}
		s.lbCache.set(cacheKey, entries, total)
	}

	minRequired := s.minCompetitorsForScope(params.Scope)
	boardReady := minRequired == 0 || total >= minRequired
	visibleEntries := entries
	if !boardReady {
		visibleEntries = []LeaderboardEntry{}
	}

	resp := LeaderboardResponse{
		Exercise:               params.Exercise,
		Scope:                  params.Scope,
		Period:                 params.Period,
		Total:                  total,
		BoardReady:             boardReady,
		CompetitorCount:        total,
		MinCompetitorsRequired: minRequired,
		Page:                   params.Page,
		PageSize:               params.PageSize,
		Limit:                  params.Limit,
		Offset:                 params.Offset,
		Entries:                visibleEntries,
	}

	if userID != "" {
		if myRank, err := executeCallerRankQuery(r.Context(), s.pool, params, loc, userID); err == nil {
			resp.MyRank = myRank
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// handleGetReferralStats returns referral and invite metrics for the caller in a single roundtrip.
func (s *Server) handleGetReferralStats(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	if s.pool == nil {
		writeJSON(w, http.StatusOK, ReferralStatsResponse{})
		return
	}

	query := `WITH ref_users AS (
	    SELECT id, email_verified FROM users WHERE invited_by = ? OR referred_by = ?
	),
	active_comps AS (
	    SELECT DISTINCT m.user_id
	    FROM max_rep_attempts m
	    JOIN ref_users ru ON ru.id = m.user_id
	    WHERE m.status = 'verified'
	)
	SELECT
	    COALESCE(u.referral_code, ''),
	    (SELECT COUNT(*) FROM ref_users) AS invite_count,
	    (SELECT COUNT(CASE WHEN email_verified = true OR email_verified = 1 THEN 1 END) FROM ref_users) AS verified_invites_count,
	    (SELECT COUNT(*) FROM active_comps) AS active_competitors_count
	FROM users u
	WHERE u.id = ?`

	var resp ReferralStatsResponse
	err := s.pool.QueryRow(r.Context(), query, userID, userID, userID).
		Scan(&resp.ReferralCode, &resp.InviteCount, &resp.VerifiedInvitesCount, &resp.ActiveCompetitorsCount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load referral info")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
