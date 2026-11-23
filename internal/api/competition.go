package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	maxRepsAllowed = 5000
	maxAttemptsPerHour = 15
	defaultLeaderboardLimit = 50
	maxLeaderboardLimit = 100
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

	var attemptID string
	var createdAt time.Time
	err := s.pool.QueryRow(r.Context(),
		`INSERT INTO max_rep_attempts (user_id, exercise, reps, proof_type, video_url, status)
		 VALUES ($1, $2, $3, $4, $5, 'pending')
		 RETURNING id, created_at`,
		userID, exercise, req.Reps, proofType, req.VideoURL).
		Scan(&attemptID, &createdAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to submit attempt")
		return
	}

	writeJSON(w, http.StatusCreated, Attempt{
		ID:        attemptID,
		UserID:    userID,
		Exercise:  exercise,
		Reps:      req.Reps,
		ProofType: proofType,
		VideoURL:  req.VideoURL,
		Status:    "pending",
		CreatedAt: createdAt.Format(time.RFC3339),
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
	          WHERE user_id = $1
	            AND ($2 = '' OR exercise = $2)
	            AND ($3 = '' OR status = $3)
	          ORDER BY created_at DESC
	          LIMIT $4 OFFSET $5`

	rows, err := s.pool.Query(r.Context(), query, userID, exercise, status, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list attempts")
		return
	}
	defer rows.Close()

	attempts := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		var createdAt time.Time
		var verifiedAt *time.Time
		var verifiedBy *string
		if err := rows.Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &verifiedBy, &a.ReviewNotes); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan attempt")
			return
		}
		a.CreatedAt = createdAt.Format(time.RFC3339)
		if verifiedAt != nil {
			v := verifiedAt.Format(time.RFC3339)
			a.VerifiedAt = &v
		}
		a.VerifiedBy = verifiedBy
		attempts = append(attempts, a)
	}

	writeJSON(w, http.StatusOK, attempts)
}

// isUserAdmin reports whether the caller has administrator privileges.
func (s *Server) isUserAdmin(ctx context.Context, userID string) (bool, error) {
	if s.pool == nil || userID == "" {
		return false, nil
	}
	var isAdmin bool
	err := s.pool.QueryRow(ctx, `SELECT is_admin FROM users WHERE id = $1`, userID).Scan(&isAdmin)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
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
	            AND ($1 = '' OR m.exercise = $1)
	          ORDER BY m.created_at ASC
	          LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(r.Context(), query, exercise, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load pending attempts")
		return
	}
	defer rows.Close()

	attempts := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		var createdAt time.Time
		if err := rows.Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &a.DisplayName, &a.Username, &a.Area, &a.District, &a.State); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan attempt")
			return
		}
		a.CreatedAt = createdAt.Format(time.RFC3339)
		attempts = append(attempts, a)
	}

	writeJSON(w, http.StatusOK, attempts)
}

type reviewAttemptRequest struct {
	Status      string  `json:"status"`
	ReviewNotes *string `json:"review_notes"`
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

	var a Attempt
	var createdAt time.Time
	var verifiedAt *time.Time
	var verifiedBy *string
	err = s.pool.QueryRow(r.Context(),
		`UPDATE max_rep_attempts
		 SET status = $1, review_notes = $2, verified_at = now(), verified_by = $3
		 WHERE id = $4
		 RETURNING id, user_id, exercise, reps, proof_type, video_url, status, created_at,
		           verified_at, verified_by, review_notes`,
		status, req.ReviewNotes, userID, attemptID).
		Scan(&a.ID, &a.UserID, &a.Exercise, &a.Reps, &a.ProofType, &a.VideoURL,
			&a.Status, &createdAt, &verifiedAt, &verifiedBy, &a.ReviewNotes)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "attempt not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update attempt")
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

// handleGetChallengeLeaderboard returns ranked verified attempts filtered by scope and period.
// Ranking is executed entirely within PostgreSQL using SQL window functions for O(1) memory overhead.
func (s *Server) handleGetChallengeLeaderboard(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	params, err := parseLeaderboardParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Auto-populate location from profile if needed and not supplied
	if params.Scope != "all" && (params.Area == nil || params.District == nil || params.State == nil) && userID != "" {
		var userArea, userDistrict, userState *string
		_ = s.pool.QueryRow(r.Context(),
			`SELECT area, district, state FROM users WHERE id = $1`, userID).
			Scan(&userArea, &userDistrict, &userState)
		if params.Area == nil && userArea != nil {
			params.Area = userArea
		}
		if params.District == nil && userDistrict != nil {
			params.District = userDistrict
		}
		if params.State == nil && userState != nil {
			params.State = userState
		}
	}

	// Filter based on scope
	var filterArea, filterDistrict, filterState *string
	switch params.Scope {
	case "area":
		filterArea = params.Area
		filterDistrict = params.District
		filterState = params.State
	case "district":
		filterDistrict = params.District
		filterState = params.State
	case "state":
		filterState = params.State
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
	      AND m.exercise = $1
	      AND (u.profile_private = false OR u.id = $2::uuid)
	      AND ($3::timestamptz IS NULL OR m.created_at >= $3)
	      AND ($4::text IS NULL OR lower(u.state) = lower($4))
	      AND ($5::text IS NULL OR lower(u.district) = lower($5))
	      AND ($6::text IS NULL OR lower(u.area) = lower($6))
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
	        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) AS rank,
	        COUNT(*) OVER() AS total_count
	    FROM user_best
	)
	SELECT
	    rank,
	    user_id,
	    display_name,
	    username,
	    area,
	    district,
	    state,
	    best_reps,
	    total_count
	FROM ranked
	ORDER BY rank ASC, latest_attempt_at ASC
	LIMIT $7 OFFSET $8`

	var callerUUID any = nil
	if userID != "" {
		callerUUID = userID
	}

	rows, err := s.pool.Query(r.Context(), query, params.Exercise, callerUUID, params.Since, filterState, filterDistrict, filterArea, params.Limit, params.Offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to load leaderboard: %v", err))
		return
	}
	defer rows.Close()

	entries := make([]LeaderboardEntry, 0)
	total := 0

	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(&e.Rank, &e.UserID, &e.DisplayName, &e.Username, &e.Area, &e.District, &e.State, &e.BestReps, &total); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan leaderboard entry")
			return
		}
		entries = append(entries, e)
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

	// Fetch caller's individual rank if authenticated
	if userID != "" {
		myRankQuery := `WITH user_best AS (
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
		      AND m.exercise = $1
		      AND ($2::timestamptz IS NULL OR m.created_at >= $2)
		      AND ($3::text IS NULL OR lower(u.state) = lower($3))
		      AND ($4::text IS NULL OR lower(u.district) = lower($4))
		      AND ($5::text IS NULL OR lower(u.area) = lower($5))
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
		        RANK() OVER (ORDER BY best_reps DESC, latest_attempt_at ASC) AS rank
		    FROM user_best
		)
		SELECT rank, user_id, display_name, username, area, district, state, best_reps
		FROM ranked
		WHERE user_id = $6::uuid`

		var myRank LeaderboardEntry
		err := s.pool.QueryRow(r.Context(), myRankQuery, params.Exercise, params.Since, filterState, filterDistrict, filterArea, userID).
			Scan(&myRank.Rank, &myRank.UserID, &myRank.DisplayName, &myRank.Username, &myRank.Area, &myRank.District, &myRank.State, &myRank.BestReps)
		if err == nil {
			resp.MyRank = &myRank
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// ReferralStatsResponse represents the invite summary for the caller.
type ReferralStatsResponse struct {
	ReferralCode           string `json:"referral_code"`
	InviteCount            int    `json:"invite_count"`
	VerifiedInvitesCount   int    `json:"verified_invites_count"`
	ActiveCompetitorsCount int    `json:"active_competitors_count"`
}

// handleGetReferralStats returns referral and invite metrics for the caller.
func (s *Server) handleGetReferralStats(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var referralCode string
	err := s.pool.QueryRow(r.Context(),
		`SELECT referral_code FROM users WHERE id = $1`, userID).Scan(&referralCode)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load referral info")
		return
	}

	var inviteCount, verifiedInvitesCount, activeCompetitorsCount int

	_ = s.pool.QueryRow(r.Context(),
		`SELECT count(*) FROM users WHERE invited_by = $1`, userID).Scan(&inviteCount)

	_ = s.pool.QueryRow(r.Context(),
		`SELECT count(*) FROM users WHERE invited_by = $1 AND email_verified = true`, userID).
		Scan(&verifiedInvitesCount)

	_ = s.pool.QueryRow(r.Context(),
		`SELECT count(DISTINCT u.id)
		 FROM users u
		 JOIN max_rep_attempts m ON m.user_id = u.id
		 WHERE u.invited_by = $1 AND m.status = 'verified'`, userID).
		Scan(&activeCompetitorsCount)

	writeJSON(w, http.StatusOK, ReferralStatsResponse{
		ReferralCode:           referralCode,
		InviteCount:            inviteCount,
		VerifiedInvitesCount:   verifiedInvitesCount,
		ActiveCompetitorsCount: activeCompetitorsCount,
	})
}
