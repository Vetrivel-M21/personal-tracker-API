package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	maxVideoURLLen        = 512
	maxRepDurationsJSON   = 2048
	maxReportDetailsLen   = 300
	maxReportsPerHour     = 20
	leaderboardCacheTTL   = 20 * time.Second
	leaderboardCacheLimit = 256
)

// AttemptReport represents a user-filed abuse/accuracy report against a score.
type AttemptReport struct {
	ID          string  `json:"id"`
	AttemptID   string  `json:"attempt_id"`
	ReporterID  string  `json:"reporter_id"`
	Reason      string  `json:"reason"`
	Details     *string `json:"details,omitempty"`
	Status      string  `json:"status"`
	ReviewedBy  *string `json:"reviewed_by,omitempty"`
	ReviewedAt  *string `json:"reviewed_at,omitempty"`
	ReviewNotes *string `json:"review_notes,omitempty"`
	CreatedAt   string  `json:"created_at"`

	// Joined attempt/user context for admin queue
	Exercise       string  `json:"exercise,omitempty"`
	Reps           int     `json:"reps,omitempty"`
	ProofType      string  `json:"proof_type,omitempty"`
	VideoURL       *string `json:"video_url,omitempty"`
	AttemptStatus  string  `json:"attempt_status,omitempty"`
	AthleteUserID  string  `json:"athlete_user_id,omitempty"`
	AthleteName    string  `json:"athlete_name,omitempty"`
	ReporterName   string  `json:"reporter_name,omitempty"`
	FlaggedReason  *string `json:"flagged_reason,omitempty"`
}

type reportAttemptRequest struct {
	Reason  string  `json:"reason"`
	Details *string `json:"details"`
}

type reviewReportRequest struct {
	Status      string  `json:"status"`
	ReviewNotes *string `json:"review_notes"`
}

type setArenaStatusRequest struct {
	Banned bool    `json:"banned"`
	Reason *string `json:"reason"`
}

// leaderboardCache caches public (non-private) leaderboard slices for short TTLs
// to reduce repeated window-ranking scans under burst traffic.
type leaderboardCache struct {
	mu      sync.RWMutex
	entries map[string]lbCacheEntry
}

type lbCacheEntry struct {
	items     []LeaderboardEntry
	total     int
	expiresAt time.Time
}

func newLeaderboardCache() *leaderboardCache {
	return &leaderboardCache{
		entries: make(map[string]lbCacheEntry),
	}
}

func (c *leaderboardCache) get(key string) ([]LeaderboardEntry, int, bool) {
	if c == nil {
		return nil, 0, false
	}
	c.mu.RLock()
	ent, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(ent.expiresAt) {
		return nil, 0, false
	}
	copied := make([]LeaderboardEntry, len(ent.items))
	copy(copied, ent.items)
	return copied, ent.total, true
}

func (c *leaderboardCache) set(key string, items []LeaderboardEntry, total int) {
	if c == nil {
		return
	}
	copied := make([]LeaderboardEntry, len(items))
	copy(copied, items)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= leaderboardCacheLimit {
		now := time.Now()
		for k, v := range c.entries {
			if now.After(v.expiresAt) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= leaderboardCacheLimit {
			clear(c.entries)
		}
	}
	c.entries[key] = lbCacheEntry{
		items:     copied,
		total:     total,
		expiresAt: time.Now().Add(leaderboardCacheTTL),
	}
}

func (c *leaderboardCache) invalidateAll() {
	if c == nil {
		return
	}
	c.mu.Lock()
	clear(c.entries)
	c.mu.Unlock()
}

// validateVideoURL ensures submitted proof video links are strict https URLs.
func validateVideoURL(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) > maxVideoURLLen {
		return nil, errors.New("video_url must be 512 characters or fewer")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return nil, errors.New("video_url must be a valid https:// link")
	}
	return &trimmed, nil
}

// validateReportReason restricts abuse report reasons to a known set.
func validateReportReason(raw string) (string, error) {
	reason := strings.ToLower(strings.TrimSpace(raw))
	switch reason {
	case "impossible_reps", "bad_form", "fake_video", "harassment", "other":
		return reason, nil
	default:
		return "", errors.New("reason must be 'impossible_reps', 'bad_form', 'fake_video', 'harassment', or 'other'")
	}
}

// evaluateAttemptAnomaly flags unusual submissions for closer admin review
// without blocking legitimate elite athletes.
func evaluateAttemptAnomaly(req submitAttemptRequest, exercise, proofType string) *string {
	flag := func(code string) *string { return &code }

	if proofType == "ai_count" {
		if req.SessionDurationSec == nil || *req.SessionDurationSec <= 0 {
			return flag("missing_ai_telemetry")
		}
		if req.AvgRepDurationMs != nil && *req.AvgRepDurationMs > 0 && *req.AvgRepDurationMs < 600 {
			return flag("pace_too_fast")
		}
		if req.MinRepDurationMs != nil && *req.MinRepDurationMs > 0 && *req.MinRepDurationMs < 450 {
			return flag("rep_too_fast")
		}
		// Total elapsed seconds must plausibly cover reps * 0.5s
		if float64(*req.SessionDurationSec) < float64(req.Reps)*0.5 {
			return flag("duration_mismatch")
		}
		if req.HalfRepsRejected > req.Reps && req.Reps >= 10 {
			return flag("excessive_half_reps")
		}
	}

	if (exercise == "pushup" && req.Reps > 120) || (exercise == "pullup" && req.Reps > 40) {
		if proofType != "video" {
			return flag("high_reps_no_video")
		}
		return flag("high_reps_review")
	}
	return nil
}

func (s *Server) isUserArenaBanned(ctx context.Context, userID string) (bool, string) {
	if s.pool == nil || userID == "" {
		return false, ""
	}
	var banned bool
	var reason *string
	if err := s.pool.QueryRow(ctx,
		`SELECT arena_banned, arena_banned_reason FROM users WHERE id = ?`, userID).
		Scan(&banned, &reason); err != nil {
		return false, ""
	}
	if !banned {
		return false, ""
	}
	if reason != nil && strings.TrimSpace(*reason) != "" {
		return true, strings.TrimSpace(*reason)
	}
	return true, "Your Arena submission access is currently suspended."
}

// notifyAttemptReviewed sends an asynchronous FCM alert when an admin reviews an attempt.
func (s *Server) notifyAttemptReviewed(userID, exercise string, reps int, status string, notes *string) {
	if !s.isFCMConfigured() || userID == "" {
		return
	}
	exLabel := "push-up"
	if exercise == "pullup" {
		exLabel = "pull-up"
	}
	var title, body string
	if status == "verified" {
		title = "Arena Score Verified"
		body = fmt.Sprintf("Your %d %s reps are now live on the leaderboard!", reps, exLabel)
	} else {
		title = "Arena Attempt Not Approved"
		if notes != nil && strings.TrimSpace(*notes) != "" {
			body = fmt.Sprintf("Your %d %s attempt was rejected: %s", reps, exLabel, strings.TrimSpace(*notes))
		} else {
			body = fmt.Sprintf("Your %d %s attempt could not be verified. Check form & proof guidelines.", reps, exLabel)
		}
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := s.sendPushToUser(ctx, userID, title, body, map[string]string{
			"type":     "arena_review",
			"status":   status,
			"exercise": exercise,
		}); err != nil {
			log.Printf("arena review push failed for user %s: %v", userID, err)
		}
	}()
}

// handleReportAttempt lets authenticated athletes report suspicious scores/videos.
func (s *Server) handleReportAttempt(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	attemptID := strings.TrimSpace(r.PathValue("id"))
	if attemptID == "" {
		writeError(w, http.StatusBadRequest, "attempt id is required")
		return
	}

	var req reportAttemptRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	reason, err := validateReportReason(req.Reason)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var detailsPtr *string
	if req.Details != nil {
		d := stripControlAndTrim(*req.Details)
		if len([]rune(d)) > maxReportDetailsLen {
			writeError(w, http.StatusBadRequest, "details must be 300 characters or fewer")
			return
		}
		if d != "" {
			detailsPtr = &d
		}
	}

	if s.limiter != nil {
		allowed, _ := s.limiter.Allow("report:user:"+userID, maxReportsPerHour, time.Hour)
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "too many reports submitted, please try again later")
			return
		}
	}

	var ownerID string
	err = s.pool.QueryRow(r.Context(), `SELECT user_id FROM max_rep_attempts WHERE id = ?`, attemptID).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "attempt not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load attempt")
		return
	}
	if ownerID == userID {
		writeError(w, http.StatusBadRequest, "you cannot report your own attempt")
		return
	}

	reportID := uuid.New().String()
	now := time.Now().UTC()
	_, err = s.pool.Exec(r.Context(),
		`INSERT INTO attempt_reports (id, attempt_id, reporter_id, reason, details, status, created_at)
		 VALUES (?, ?, ?, ?, ?, 'open', ?)`,
		reportID, attemptID, userID, reason, detailsPtr, now)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "you have already reported this attempt")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to submit report")
		return
	}

	writeJSON(w, http.StatusCreated, AttemptReport{
		ID:         reportID,
		AttemptID:  attemptID,
		ReporterID: userID,
		Reason:     reason,
		Details:    detailsPtr,
		Status:     "open",
		CreatedAt:  now.Format(time.RFC3339),
	})
}

// handleAdminListReports returns abuse reports for admin moderation.
func (s *Server) handleAdminListReports(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), userID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "" {
		status = "open"
	}
	if status != "open" && status != "resolved" && status != "dismissed" && status != "all" {
		writeError(w, http.StatusBadRequest, "status must be 'open', 'resolved', 'dismissed', or 'all'")
		return
	}

	limit := parseIntOrDefault(r.URL.Query().Get("limit"), defaultLeaderboardLimit, 1, maxLeaderboardLimit)
	offset := parseIntOrDefault(r.URL.Query().Get("offset"), 0, 0, 100000)

	rows, err := s.pool.Query(r.Context(),
		`SELECT r.id, r.attempt_id, r.reporter_id, r.reason, r.details, r.status,
		        r.reviewed_by, r.reviewed_at, r.review_notes, r.created_at,
		        m.exercise, m.reps, m.proof_type, m.video_url, m.status, m.user_id, m.flagged_reason,
		        au.display_name, ru.display_name
		 FROM attempt_reports r
		 JOIN max_rep_attempts m ON m.id = r.attempt_id
		 JOIN users au ON au.id = m.user_id
		 JOIN users ru ON ru.id = r.reporter_id
		 WHERE (? = 'all' OR r.status = ?)
		 ORDER BY r.created_at ASC
		 LIMIT ? OFFSET ?`,
		status, status, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load reports")
		return
	}
	defer rows.Close()

	reports := make([]AttemptReport, 0)
	for rows.Next() {
		var rep AttemptReport
		var createdAt time.Time
		var reviewedAt *time.Time
		if err := rows.Scan(
			&rep.ID, &rep.AttemptID, &rep.ReporterID, &rep.Reason, &rep.Details, &rep.Status,
			&rep.ReviewedBy, &reviewedAt, &rep.ReviewNotes, &createdAt,
			&rep.Exercise, &rep.Reps, &rep.ProofType, &rep.VideoURL, &rep.AttemptStatus,
			&rep.AthleteUserID, &rep.FlaggedReason, &rep.AthleteName, &rep.ReporterName,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan report")
			return
		}
		rep.CreatedAt = createdAt.Format(time.RFC3339)
		if reviewedAt != nil {
			v := reviewedAt.Format(time.RFC3339)
			rep.ReviewedAt = &v
		}
		reports = append(reports, rep)
	}
	writeJSON(w, http.StatusOK, reports)
}

// handleAdminReviewReport resolves or dismisses an abuse report.
func (s *Server) handleAdminReviewReport(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), userID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	reportID := strings.TrimSpace(r.PathValue("id"))
	if reportID == "" {
		writeError(w, http.StatusBadRequest, "report id is required")
		return
	}

	var req reviewReportRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "resolved" && status != "dismissed" {
		writeError(w, http.StatusBadRequest, "status must be 'resolved' or 'dismissed'")
		return
	}

	var notesPtr *string
	if req.ReviewNotes != nil {
		n := stripControlAndTrim(*req.ReviewNotes)
		if len([]rune(n)) > maxReportDetailsLen {
			writeError(w, http.StatusBadRequest, "review_notes must be 300 characters or fewer")
			return
		}
		if n != "" {
			notesPtr = &n
		}
	}

	now := time.Now().UTC()
	res, err := s.pool.Exec(r.Context(),
		`UPDATE attempt_reports SET status = ?, review_notes = ?, reviewed_by = ?, reviewed_at = ? WHERE id = ?`,
		status, notesPtr, userID, now, reportID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update report")
		return
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		writeError(w, http.StatusNotFound, "report not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":           reportID,
		"status":       status,
		"review_notes": notesPtr,
		"reviewed_by":  userID,
		"reviewed_at":  now.Format(time.RFC3339),
	})
}

// handleAdminSetArenaStatus bans or unbans a user from submitting to Arena and removes them from leaderboards.
func (s *Server) handleAdminSetArenaStatus(w http.ResponseWriter, r *http.Request) {
	adminID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), adminID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	targetUserID := strings.TrimSpace(r.PathValue("id"))
	if targetUserID == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	if targetUserID == adminID {
		writeError(w, http.StatusBadRequest, "cannot modify your own arena ban status")
		return
	}

	var req setArenaStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var reasonPtr *string
	if req.Banned && req.Reason != nil {
		cleaned := stripControlAndTrim(*req.Reason)
		if len([]rune(cleaned)) > 200 {
			writeError(w, http.StatusBadRequest, "reason must be 200 characters or fewer")
			return
		}
		if cleaned != "" {
			reasonPtr = &cleaned
		}
	}

	res, err := s.pool.Exec(r.Context(),
		`UPDATE users SET arena_banned = ?, arena_banned_reason = ?, updated_at = now() WHERE id = ?`,
		req.Banned, reasonPtr, targetUserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update arena status")
		return
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	s.lbCache.invalidateAll()

	_ = s.RecordEvent(r.Context(), CreateGrowthEventInput{
		UserID:    &adminID,
		EventName: "admin_arena_status_updated",
		Metadata: map[string]any{
			"target_user_id": targetUserID,
			"banned":         req.Banned,
		},
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":             targetUserID,
		"arena_banned":        req.Banned,
		"arena_banned_reason": reasonPtr,
	})
}
