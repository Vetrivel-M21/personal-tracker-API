package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Allowed event names for first-party product and growth tracking.
var allowedGrowthEvents = map[string]bool{
	"signup":             true,
	"attempt_submitted":  true,
	"share_tapped":       true,
	"invite_link_opened": true,
	"invited_signup":     true,
	"challenge_viewed":   true,
}

// GrowthEvent represents a stored telemetry record in growth_events.
type GrowthEvent struct {
	ID        string         `json:"id"`
	UserID    *string        `json:"user_id,omitempty"`
	EventName string         `json:"event_name"`
	Metadata  map[string]any `json:"metadata"`
	CreatedAt string         `json:"created_at"`
}

// CreateGrowthEventInput holds the parameters required to persist an event.
type CreateGrowthEventInput struct {
	UserID    *string
	EventName string
	Metadata  map[string]any
}

// recordEventRequest defines the JSON payload received on POST /api/events.
type recordEventRequest struct {
	EventName string         `json:"event_name"`
	Metadata  map[string]any `json:"metadata"`
}

// DailyMetric holds aggregated event counts for a specific calendar day.
type DailyMetric struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// GrowthMetricsResponse returns day-by-day telemetry for product analytics.
type GrowthMetricsResponse struct {
	DailySignups           []DailyMetric `json:"daily_signups"`
	DailyInvitedSignups    []DailyMetric `json:"daily_invited_signups"`
	DailyAttemptsSubmitted []DailyMetric `json:"daily_attempts_submitted"`
	DailyShareTapped       []DailyMetric `json:"daily_share_tapped"`
	DailyInviteLinkOpened  []DailyMetric `json:"daily_invite_link_opened"`
	TotalSignups           int           `json:"total_signups"`
	TotalInvitedSignups    int           `json:"total_invited_signups"`
	TotalShares            int           `json:"total_shares"`
	TotalAttempts          int           `json:"total_attempts"`
}

// validateEventName checks whether an event identifier matches our allowed catalog.
func validateEventName(name string) error {
	normalized := strings.ToLower(strings.TrimSpace(name))
	if normalized == "" {
		return errors.New("event_name is required")
	}
	if !allowedGrowthEvents[normalized] {
		return fmt.Errorf("unrecognized event_name: '%s'", normalized)
	}
	return nil
}

// RecordEvent records a domain event directly into the database.
// It fails gracefully without interrupting primary user interactions.
func (s *Server) RecordEvent(ctx context.Context, input CreateGrowthEventInput) error {
	if s.pool == nil {
		return nil
	}

	eventName := strings.ToLower(strings.TrimSpace(input.EventName))
	if err := validateEventName(eventName); err != nil {
		return err
	}

	metadata := input.Metadata
	if metadata == nil {
		metadata = make(map[string]any)
	}

	metaBytes, err := json.Marshal(metadata)
	if err != nil {
		metaBytes = []byte("{}")
	}

	eventID := uuid.New().String()
	query := `INSERT INTO growth_events (id, user_id, event_name, metadata)
	          VALUES (?, ?, ?, ?)`
	_, err = s.pool.Exec(ctx, query, eventID, input.UserID, eventName, string(metaBytes))
	if err != nil {
		log.Printf("growth_events: failed to record '%s': %v", eventName, err)
	}
	return err
}

// handleRecordEvent processes incoming telemetry from the mobile app or web client.
// Rate limited by IP or user to prevent spamming.
func (s *Server) handleRecordEvent(w http.ResponseWriter, r *http.Request) {
	var req recordEventRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	eventName := strings.ToLower(strings.TrimSpace(req.EventName))
	if err := validateEventName(eventName); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var userPtr *string
	if userID, ok := userIDFromContext(r.Context()); ok && userID != "" {
		userPtr = &userID
	}

	// Rate limit anonymous public clicks to prevent denial of service
	if userPtr == nil && s.limiter != nil {
		ip := clientIP(r)
		allowed, _ := s.limiter.Allow("events:ip:"+ip, 60, time.Minute)
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
	}

	if err := s.RecordEvent(r.Context(), CreateGrowthEventInput{
		UserID:    userPtr,
		EventName: eventName,
		Metadata:  req.Metadata,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record event")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"success": true})
}

// handleGetGrowthMetrics aggregates stored events into daily signups, invites, and shares.
func (s *Server) handleGetGrowthMetrics(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	isAdmin, err := s.isUserAdmin(r.Context(), userID)
	if err != nil || !isAdmin {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	days := parseIntOrDefault(r.URL.Query().Get("days"), 30, 1, 90)

	resp, err := fetchGrowthMetrics(r.Context(), s.pool, days)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to aggregate growth metrics")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// fetchDailyEventSeries returns chronological counts for an event over the requested day window.
func fetchDailyEventSeries(ctx context.Context, pool *DB, eventName string, days int) ([]DailyMetric, error) {
	query := `SELECT DATE_FORMAT(created_at, '%Y-%m-%d') AS day, COUNT(*) AS count
	          FROM growth_events
	          WHERE event_name = ?
	            AND created_at >= DATE_SUB(NOW(), INTERVAL ? DAY)
	          GROUP BY DATE_FORMAT(created_at, '%Y-%m-%d')
	          ORDER BY day ASC`

	countsMap := make(map[string]int)
	if pool != nil {
		rows, err := pool.Query(ctx, query, eventName, days)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var day string
				var count int
				if err := rows.Scan(&day, &count); err == nil {
					countsMap[day] = count
				}
			}
		}
	}

	// Generate unbroken chronological series
	now := time.Now().UTC()
	series := make([]DailyMetric, 0, days)
	for i := days - 1; i >= 0; i-- {
		dateStr := now.AddDate(0, 0, -i).Format("2006-01-02")
		series = append(series, DailyMetric{
			Date:  dateStr,
			Count: countsMap[dateStr],
		})
	}

	return series, nil
}

// fetchTotalEventCount returns the all-time count for a specific event.
func fetchTotalEventCount(ctx context.Context, pool *DB, eventName string) (int, error) {
	if pool == nil {
		return 0, nil
	}
	var count int
	err := pool.QueryRow(ctx,
		`SELECT count(*) FROM growth_events WHERE event_name = ?`, eventName).Scan(&count)
	return count, err
}

// fetchGrowthMetrics aggregates series and totals for the admin growth dashboard.
func fetchGrowthMetrics(ctx context.Context, pool *DB, days int) (*GrowthMetricsResponse, error) {
	signups, err := fetchDailyEventSeries(ctx, pool, "signup", days)
	if err != nil {
		return nil, err
	}
	invitedSignups, err := fetchDailyEventSeries(ctx, pool, "invited_signup", days)
	if err != nil {
		return nil, err
	}
	attempts, err := fetchDailyEventSeries(ctx, pool, "attempt_submitted", days)
	if err != nil {
		return nil, err
	}
	shares, err := fetchDailyEventSeries(ctx, pool, "share_tapped", days)
	if err != nil {
		return nil, err
	}
	inviteOpens, err := fetchDailyEventSeries(ctx, pool, "invite_link_opened", days)
	if err != nil {
		return nil, err
	}

	totalSignups, _ := fetchTotalEventCount(ctx, pool, "signup")
	totalInvited, _ := fetchTotalEventCount(ctx, pool, "invited_signup")
	totalShares, _ := fetchTotalEventCount(ctx, pool, "share_tapped")
	totalAttempts, _ := fetchTotalEventCount(ctx, pool, "attempt_submitted")

	return &GrowthMetricsResponse{
		DailySignups:           signups,
		DailyInvitedSignups:    invitedSignups,
		DailyAttemptsSubmitted: attempts,
		DailyShareTapped:       shares,
		DailyInviteLinkOpened:  inviteOpens,
		TotalSignups:           totalSignups,
		TotalInvitedSignups:    totalInvited,
		TotalShares:            totalShares,
		TotalAttempts:          totalAttempts,
	}, nil
}
