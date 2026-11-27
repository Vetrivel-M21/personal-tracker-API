package api

import (
	"context"
	"database/sql"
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
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	Exercise    string  `json:"exercise"`
	Reps        int     `json:"reps"`
	ProofType   string  `json:"proof_type"`
	VideoURL    *string `json:"video_url,omitempty"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	VerifiedAt  *string `json:"verified_at,omitempty"`
	VerifiedBy  *string `json:"verified_by,omitempty"`
	ReviewNotes *string `json:"review_notes,omitempty"`
	DisplayName string  `json:"display_name,omitempty"`
	Username    string  `json:"username,omitempty"`
	Area        *string `json:"area,omitempty"`
	District    *string `json:"district,omitempty"`
	State       *string `json:"state,omitempty"`
}

type submitAttemptRequest struct {
	Exercise  string  `json:"exercise"`
	Reps      int     `json:"reps"`
	ProofType string  `json:"proof_type"`
	VideoURL  *string `json:"video_url"`
}

type reviewAttemptRequest struct {
	Status      string  `json:"status"`
	ReviewNotes *string `json:"review_notes"`
}

// LeaderboardEntry represents a ranked competitor in the challenge leaderboard.
type LeaderboardEntry struct {
	Rank        int     `json:"rank"`
	UserID      string  `json:"user_id"`
	DisplayName string  `json:"display_name"`
	Username    string  `json:"username"`
	Area        *string `json:"area"`
	District    *string `json:"district"`
	State       *string `json:"state"`
	BestReps    int     `json:"best_reps"`
}

// LeaderboardResponse holds the paginated leaderboard and the caller's rank.
type LeaderboardResponse struct {
	Exercise string             `json:"exercise"`
	Scope    string             `json:"scope"`
	Period   string             `json:"period"`
	Total    int                `json:"total"`
	Limit    int                `json:"limit"`
	Offset   int                `json:"offset"`
	Entries  []LeaderboardEntry `json:"entries"`
	MyRank   *LeaderboardEntry  `json:"my_rank,omitempty"`
}

type leaderboardParams struct {
	Exercise string
	Scope    string
	Period   string
	Area     *string
	District *string
	State    *string
	Since    *time.Time
	Limit    int
	Offset   int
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
	if reps < 0 || reps > maxRepsAllowed {
		return fmt.Errorf("reps must be between 0 and %d", maxRepsAllowed)
	}
	if proofType != "manual" && proofType != "video" && proofType != "ai_count" {
		return errors.New("proof_type must be 'manual', 'video', or 'ai_count'")
	}
	return nil
}

// handleSubmitAttempt records a user's max-rep push-up or pull-up attempt.
func (s *Server) handleSubmitAttempt(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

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

	if s.limiter != nil {
		allowed, _ := s.limiter.Allow("attempt:user:"+userID, maxAttemptsPerHour, time.Hour)
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "too many attempt submissions, please try again later")
			return
		}
	}

	attemptID := uuid.New().String()
	now := time.Now().UTC()

	query := `INSERT INTO max_rep_attempts (id, user_id, exercise, reps, proof_type, video_url, status, created_at)
	          VALUES (?, ?, ?, ?, ?, ?, 'pending', ?)`
	_, err := s.pool.Exec(r.Context(), query, attemptID, userID, exercise, req.Reps, proofType, req.VideoURL, now)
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
		},
	})

	writeJSON(w, http.StatusCreated, Attempt{
		ID:        attemptID,
		UserID:    userID,
		Exercise:  exercise,
		Reps:      req.Reps,
		ProofType: proofType,
		VideoURL:  req.VideoURL,
		Status:    "pending",
		CreatedAt: now.Format(time.RFC3339),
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
	                 verified_at, verified_by, review_notes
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
		if err := rows.Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &verifiedBy, &a.ReviewNotes); err != nil {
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

// handleAdminListPendingAttempts lists pending attempts awaiting review.
func (s *Server) handleAdminListPendingAttempts(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), userID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	exercise := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("exercise")))
	limit := parseIntOrDefault(r.URL.Query().Get("limit"), defaultLeaderboardLimit, 1, maxLeaderboardLimit)
	offset := parseIntOrDefault(r.URL.Query().Get("offset"), 0, 0, 100000)

	query := `SELECT m.id, m.user_id, m.exercise, m.reps, m.proof_type, m.video_url, m.status,
	                 m.created_at, u.display_name, u.username, u.area, u.district, u.state
	          FROM max_rep_attempts m
	          JOIN users u ON u.id = m.user_id
	          WHERE m.status = 'pending'
	            AND (? = '' OR m.exercise = ?)
	          ORDER BY m.created_at ASC
	          LIMIT ? OFFSET ?`

	rows, err := s.pool.Query(r.Context(), query, exercise, exercise, limit, offset)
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

func scanAdminPendingAttempts(rows *sql.Rows) ([]Attempt, error) {
	attempts := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		var createdAt time.Time
		if err := rows.Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &a.DisplayName, &a.Username, &a.Area, &a.District, &a.State); err != nil {
			return nil, err
		}
		a.CreatedAt = createdAt.Format(time.RFC3339)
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

	now := time.Now().UTC()
	updateQuery := `UPDATE max_rep_attempts
	                SET status = ?, review_notes = ?, verified_at = ?, verified_by = ?
	                WHERE id = ?`
	res, err := s.pool.Exec(r.Context(), updateQuery, status, req.ReviewNotes, now, userID, attemptID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update attempt")
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		writeError(w, http.StatusNotFound, "attempt not found")
		return
	}

	var a Attempt
	var createdAt time.Time
	var verifiedAt *time.Time
	var verifiedBy *string
	selectQuery := `SELECT id, user_id, exercise, reps, proof_type, video_url, status, created_at,
	                       verified_at, verified_by, review_notes
	                FROM max_rep_attempts WHERE id = ?`
	err = s.pool.QueryRow(r.Context(), selectQuery, attemptID).
		Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &verifiedBy, &a.ReviewNotes)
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

	writeJSON(w, http.StatusOK, a)
}

// parseLeaderboardParams extracts and validates all query parameters for the leaderboard.
func parseLeaderboardParams(r *http.Request) (leaderboardParams, error) {
	exercise := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("exercise")))
	if exercise == "" {
		exercise = "pushup"
	}
	if exercise != "pushup" && exercise != "pullup" {
		return leaderboardParams{}, errors.New("exercise must be 'pushup' or 'pullup'")
	}

	scope := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("scope")))
	if scope == "" {
		scope = "all"
	}
	if scope != "area" && scope != "district" && scope != "state" && scope != "all" {
		return leaderboardParams{}, errors.New("scope must be 'area', 'district', 'state', or 'all'")
	}

	period := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("period")))
	if period == "" {
		period = "all_time"
	}
	if period != "week" && period != "all_time" {
		return leaderboardParams{}, errors.New("period must be 'week' or 'all_time'")
	}

	var sinceParam *time.Time
	if period == "week" {
		now := time.Now().UTC()
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		monday := now.AddDate(0, 0, -(weekday - 1))
		startOfWeek := time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
		sinceParam = &startOfWeek
	}

	area := strings.TrimSpace(r.URL.Query().Get("area"))
	district := strings.TrimSpace(r.URL.Query().Get("district"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))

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

	return leaderboardParams{
		Exercise: exercise,
		Scope:    scope,
		Period:   period,
		Area:     areaPtr,
		District: districtPtr,
		State:    statePtr,
		Since:    sinceParam,
		Limit:    parseIntOrDefault(r.URL.Query().Get("limit"), defaultLeaderboardLimit, 1, maxLeaderboardLimit),
		Offset:   parseIntOrDefault(r.URL.Query().Get("offset"), 0, 0, 100000),
	}, nil
}

// resolveLocationScope extracts filtering criteria based on user territory fallback.
func resolveLocationScope(ctx context.Context, pool *DB, userID string, params leaderboardParams) (state, district, area *string) {
	userArea := params.Area
	userDistrict := params.District
	userState := params.State

	if params.Scope != "all" && (userArea == nil || userDistrict == nil || userState == nil) && userID != "" && pool != nil {
		var dbArea, dbDistrict, dbState *string
		_ = pool.QueryRow(ctx, `SELECT area, district, state FROM users WHERE id = ?`, userID).
			Scan(&dbArea, &dbDistrict, &dbState)
		if userArea == nil {
			userArea = dbArea
		}
		if userDistrict == nil {
			userDistrict = dbDistrict
		}
		if userState == nil {
			userState = dbState
		}
	}

	switch params.Scope {
	case "area":
		return userState, userDistrict, userArea
	case "district":
		return userState, userDistrict, nil
	case "state":
		return userState, nil, nil
	default:
		return nil, nil, nil
	}
}

// executeLeaderboardQuery executes window-ranked leaderboard aggregation in MySQL 8.0+.
func executeLeaderboardQuery(ctx context.Context, pool *DB, params leaderboardParams,
	state, district, area *string, callerUUID any) ([]LeaderboardEntry, int, error) {

	if pool == nil {
		return []LeaderboardEntry{}, 0, nil
	}

	query := `WITH user_best AS (
	    SELECT
	        u.id AS user_id,
	        u.display_name,
	        u.username,
	        u.area,
	        u.district,
	        u.state,
	        MAX(m.reps) AS best_reps,
	        MAX(m.created_at) AS latest_attempt_at
	    FROM users u
	    JOIN max_rep_attempts m ON m.user_id = u.id
	    WHERE m.status = 'verified'
	      AND m.exercise = ?
	      AND (u.profile_private = false OR u.id = ?)
	      AND (? IS NULL OR m.created_at >= ?)
	      AND (? IS NULL OR lower(u.state) = lower(?))
	      AND (? IS NULL OR lower(u.district) = lower(?))
	      AND (? IS NULL OR lower(u.area) = lower(?))
	    GROUP BY u.id, u.display_name, u.username, u.area, u.district, u.state
	),
	ranked AS (
	    SELECT
	        user_id,
	        display_name,
	        username,
	        area,
	        district,
	        state,
	        best_reps,
	        latest_attempt_at,
	        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) AS competitor_rank,
	        COUNT(*) OVER() AS total_count
	    FROM user_best
	)
	SELECT
	    competitor_rank,
	    user_id,
	    display_name,
	    username,
	    area,
	    district,
	    state,
	    best_reps,
	    total_count
	FROM ranked
	ORDER BY competitor_rank ASC, latest_attempt_at ASC
	LIMIT ? OFFSET ?`

	rows, err := pool.Query(ctx, query,
		params.Exercise,
		callerUUID,
		params.Since, params.Since,
		state, state,
		district, district,
		area, area,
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
		if err := rows.Scan(&e.Rank, &e.UserID, &e.DisplayName, &e.Username, &e.Area, &e.District, &e.State, &e.BestReps, &total); err != nil {
			return nil, 0, err
		}
		entries = append(entries, e)
	}

	return entries, total, nil
}

// executeCallerRankQuery fetches the caller's rank in the selected leaderboard partition.
func executeCallerRankQuery(ctx context.Context, pool *DB, params leaderboardParams,
	state, district, area *string, userID string) (*LeaderboardEntry, error) {

	if pool == nil {
		return nil, errors.New("no pool")
	}

	query := `WITH user_best AS (
	    SELECT
	        u.id AS user_id,
	        u.display_name,
	        u.username,
	        u.area,
	        u.district,
	        u.state,
	        MAX(m.reps) AS best_reps,
	        MAX(m.created_at) AS latest_attempt_at
	    FROM users u
	    JOIN max_rep_attempts m ON m.user_id = u.id
	    WHERE m.status = 'verified'
	      AND m.exercise = ?
	      AND (? IS NULL OR m.created_at >= ?)
	      AND (? IS NULL OR lower(u.state) = lower(?))
	      AND (? IS NULL OR lower(u.district) = lower(?))
	      AND (? IS NULL OR lower(u.area) = lower(?))
	    GROUP BY u.id, u.display_name, u.username, u.area, u.district, u.state
	),
	ranked AS (
	    SELECT
	        user_id,
	        display_name,
	        username,
	        area,
	        district,
	        state,
	        best_reps,
	        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) AS competitor_rank
	    FROM user_best
	)
	SELECT competitor_rank, user_id, display_name, username, area, district, state, best_reps
	FROM ranked
	WHERE user_id = ?`

	var myRank LeaderboardEntry
	err := pool.QueryRow(ctx, query,
		params.Exercise,
		params.Since, params.Since,
		state, state,
		district, district,
		area, area,
		userID,
	).Scan(&myRank.Rank, &myRank.UserID, &myRank.DisplayName, &myRank.Username, &myRank.Area, &myRank.District, &myRank.State, &myRank.BestReps)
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

	state, district, area := resolveLocationScope(r.Context(), s.pool, userID, params)

	var callerUUID any = ""
	if userID != "" {
		callerUUID = userID
	}

	entries, total, err := executeLeaderboardQuery(r.Context(), s.pool, params, state, district, area, callerUUID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to load leaderboard: %v", err))
		return
	}

	resp := LeaderboardResponse{
		Exercise: params.Exercise,
		Scope:    params.Scope,
		Period:   params.Period,
		Total:    total,
		Limit:    params.Limit,
		Offset:   params.Offset,
		Entries:  entries,
	}

	if userID != "" {
		if myRank, err := executeCallerRankQuery(r.Context(), s.pool, params, state, district, area, userID); err == nil {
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
