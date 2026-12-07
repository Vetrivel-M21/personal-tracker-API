package api

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

func mondayOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return time.Date(t.Year(), t.Month(), t.Day()-(weekday-1), 0, 0, 0, 0, time.UTC)
}

var validFocusSessionTypes = map[string]bool{"Focus": true, "Meditation": true}

const dailyFocusXPCap = 120

type focusSessionResponse struct {
	ID              string `json:"id"`
	SessionType     string `json:"session_type"`
	DurationMinutes int    `json:"duration_minutes"`
	CompletedAt     string `json:"completed_at"`
}

type logFocusSessionRequest struct {
	SessionType     string `json:"session_type"`
	DurationMinutes int    `json:"duration_minutes"`
}

func (s *Server) handleLogFocusSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req logFocusSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validFocusSessionTypes[req.SessionType] {
		writeError(w, http.StatusBadRequest, "session_type must be Focus or Meditation")
		return
	}
	if req.DurationMinutes < 1 || req.DurationMinutes > 180 {
		writeError(w, http.StatusBadRequest, "duration_minutes must be between 1 and 180")
		return
	}

	var session focusSessionResponse
	session.ID = uuid.New().String()
	session.SessionType = req.SessionType
	session.DurationMinutes = req.DurationMinutes
	now := time.Now().UTC()
	session.CompletedAt = now.Format(time.RFC3339)

	var (
		totalThisWeek int
		xpGained      int
		newXP         int
		oldLevel      int
		newLevel      int
		oldRank       string
		newRank       string
		xpInto        int
		xpForNext     int
	)

	txErr := withTx(r.Context(), s.pool, func(tx *Tx) error {
		loc := loadUserLocation(r.Context(), tx, userID)
		localTodayStart := questDateTimeInLocation(now, loc).UTC()

		var priorTodayCount int
		_ = tx.QueryRow(r.Context(),
			`SELECT COUNT(*) FROM focus_sessions WHERE user_id = $1 AND completed_at >= $2`,
			userID, localTodayStart).Scan(&priorTodayCount)

		if _, err := tx.Exec(r.Context(),
			`INSERT INTO focus_sessions (id, user_id, session_type, duration_minutes, completed_at)
			 VALUES ($1, $2, $3, $4, $5)`,
			session.ID, userID, req.SessionType, req.DurationMinutes, now); err != nil {
			return err
		}

		weekStart := mondayOfWeek(now)
		if err := tx.QueryRow(r.Context(),
			`SELECT COALESCE(SUM(duration_minutes), 0) FROM focus_sessions
			 WHERE user_id = $1 AND completed_at >= $2`, userID, weekStart).Scan(&totalThisWeek); err != nil {
			return err
		}

		var preXP int
		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&preXP); err != nil {
			return err
		}
		oldLevel, _, _ = levelFromXP(preXP)
		oldRank = hunterRankFromLevel(oldLevel)

		var todayFocusXP int
		_ = tx.QueryRow(r.Context(),
			`SELECT COALESCE(SUM(amount), 0) FROM xp_events
			 WHERE user_id = $1 AND source = 'focus' AND created_at >= $2`,
			userID, localTodayStart).Scan(&todayFocusXP)

		xpGained = req.DurationMinutes
		if xpGained > 60 {
			xpGained = 60
		}
		remaining := dailyFocusXPCap - todayFocusXP
		if remaining <= 0 {
			xpGained = 0
		} else if xpGained > remaining {
			xpGained = remaining
		}

		if xpGained > 0 {
			evID := uuid.New().String()
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO xp_events (id, user_id, amount, source, source_id) VALUES ($1,$2,$3,'focus',$4)`,
				evID, userID, xpGained, session.ID); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(),
				`UPDATE users SET xp = xp + $2, updated_at = now() WHERE id = $1`,
				userID, xpGained); err != nil {
				return err
			}
		}

		if priorTodayCount == 0 && req.DurationMinutes >= 15 {
			_, _ = ensureUserStats(r.Context(), tx, userID)
			_, _ = tx.Exec(r.Context(),
				`UPDATE user_stats SET end_stat = end_stat + 1, updated_at = now() WHERE user_id = $1`,
				userID)
		}

		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&newXP); err != nil {
			return err
		}
		newLevel, xpInto, xpForNext = levelFromXP(newXP)
		newRank = hunterRankFromLevel(newLevel)
		return nil
	})
	if txErr != nil {
		writeError(w, http.StatusInternalServerError, "failed to log session")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"session":                 session,
		"total_minutes_this_week": totalThisWeek,
		"xp_gained":               xpGained,
		"xp":                      newXP,
		"level":                   newLevel,
		"rank":                    newRank,
		"xp_into_level":           xpInto,
		"xp_for_next_level":       xpForNext,
		"old_level":               oldLevel,
		"new_level":               newLevel,
		"old_rank":                oldRank,
		"new_rank":                newRank,
	})
}

func (s *Server) handleListFocusSessions(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	limit := parseIntOrDefault(r.URL.Query().Get("limit"), 20, 1, 200)
	offset := parseIntOrDefault(r.URL.Query().Get("offset"), 0, 0, 1_000_000)

	rows, err := s.pool.Query(r.Context(),
		`SELECT id, session_type, duration_minutes, completed_at FROM focus_sessions
		 WHERE user_id = $1 ORDER BY completed_at DESC`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load sessions")
		return
	}
	all := []focusSessionResponse{}
	for rows.Next() {
		var session focusSessionResponse
		var completedAt time.Time
		if err := rows.Scan(&session.ID, &session.SessionType, &session.DurationMinutes, &completedAt); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, "failed to load sessions")
			return
		}
		session.CompletedAt = completedAt.Format(time.RFC3339)
		all = append(all, session)
	}
	rowErr := rows.Err()
	rows.Close()
	if rowErr != nil {
		writeError(w, http.StatusInternalServerError, "failed to load sessions")
		return
	}

	weekStart := mondayOfWeek(time.Now().UTC())
	var totalThisWeek int
	if err := s.pool.QueryRow(r.Context(),
		`SELECT COALESCE(SUM(duration_minutes), 0) FROM focus_sessions
		 WHERE user_id = $1 AND completed_at >= $2`, userID, weekStart).Scan(&totalThisWeek); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load sessions")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"entries":                 paginate(all, limit, offset),
		"total":                   len(all),
		"total_minutes_this_week": totalThisWeek,
	})
}
