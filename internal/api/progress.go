package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

var validMoods = map[string]bool{"Great": true, "Good": true, "Average": true, "Bad": true}

type progressEntryResponse struct {
	ID                string         `json:"id"`
	Date              string         `json:"date"`
	CompletedHabitIDs []string       `json:"completed_habit_ids"`
	HabitLogs         map[string]int `json:"habit_logs,omitempty"`
	LearningHours     float64        `json:"learning_hours"`
	Mood              string         `json:"mood"`
	Energy            *int           `json:"energy,omitempty"`
	SleepQuality      *int           `json:"sleep_quality,omitempty"`
	WeightKg          *float64       `json:"weight_kg,omitempty"`
	Notes             string         `json:"notes"`
}

// rowScanner is satisfied by both *sql.Row (QueryRow) and *sql.Rows (after
// Next()), letting scanProgressEntry serve both single-row and
// multi-row callers.
type rowScanner interface {
	Scan(dest ...any) error
}

// scanProgressEntry scans a progress row shared by every handler that reads/writes daily_progress.
func scanProgressEntry(sc rowScanner) (progressEntryResponse, error) {
	var entry progressEntryResponse
	var date time.Time
	var completedRaw []byte
	var habitLogsRaw []byte
	var notes *string

	if err := sc.Scan(
		&entry.ID,
		&date,
		&completedRaw,
		&habitLogsRaw,
		&entry.LearningHours,
		&entry.Mood,
		&entry.Energy,
		&entry.SleepQuality,
		&entry.WeightKg,
		&notes,
	); err != nil {
		return progressEntryResponse{}, err
	}
	entry.Date = date.Format("2006-01-02")
	if notes != nil {
		entry.Notes = *notes
	}
	if err := json.Unmarshal(completedRaw, &entry.CompletedHabitIDs); err != nil {
		return progressEntryResponse{}, fmt.Errorf("unmarshal completed_habits: %w", err)
	}
	if entry.CompletedHabitIDs == nil {
		entry.CompletedHabitIDs = []string{}
	}
	if len(habitLogsRaw) > 0 && string(habitLogsRaw) != "null" {
		var parsed map[string]int
		if err := json.Unmarshal(habitLogsRaw, &parsed); err == nil && len(parsed) > 0 {
			entry.HabitLogs = parsed
		}
	}
	return entry, nil
}

const progressColumns = `id, date, completed_habits, habit_logs, learning_hours, mood, energy, sleep_quality, weight_kg, notes`

func loadHabitXPMap(ctx context.Context, db dbExecutor, userID string) map[string]int {
	xpMap := make(map[string]int)
	rows, err := db.Query(ctx, `SELECT id, xp_reward FROM habits WHERE user_id = $1`, userID)
	if err != nil {
		return xpMap
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var xp int
		if err := rows.Scan(&id, &xp); err == nil {
			if xp <= 0 {
				xp = 10
			}
			xpMap[id] = xp
		}
	}
	return xpMap
}

func computeProgressXP(completedIDs []string, learningHours float64, habitXPMap map[string]int) int {
	seen := make(map[string]bool, len(completedIDs))
	total := 0
	for _, id := range completedIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		reward, ok := habitXPMap[id]
		if !ok || reward <= 0 {
			reward = 10
		}
		total += reward
	}
	total += int(learningHours * 20)
	return total
}

func (s *Server) handleGetProgress(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	date := r.PathValue("date")

	row := s.pool.QueryRow(r.Context(),
		`SELECT `+progressColumns+` FROM daily_progress WHERE user_id = $1 AND date = $2`, userID, date)
	entry, err := scanProgressEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "no progress entry for that date")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load progress")
		return
	}

	writeJSON(w, http.StatusOK, entry)
}

func (s *Server) handleListProgress(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	query := `SELECT ` + progressColumns + ` FROM daily_progress WHERE user_id = $1`
	args := []any{userID}
	if from != "" {
		args = append(args, from)
		query += fmt.Sprintf(" AND date >= $%d", len(args))
	}
	if to != "" {
		args = append(args, to)
		query += fmt.Sprintf(" AND date <= $%d", len(args))
	}
	query += " ORDER BY date"

	rows, err := s.pool.Query(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load progress")
		return
	}
	defer rows.Close()

	entries := []progressEntryResponse{}
	for rows.Next() {
		entry, err := scanProgressEntry(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load progress")
			return
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load progress")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "total": len(entries)})
}

type upsertProgressRequest struct {
	CompletedHabitIDs []string       `json:"completed_habit_ids"`
	HabitLogs         map[string]int `json:"habit_logs,omitempty"`
	LearningHours     float64        `json:"learning_hours"`
	Mood              string         `json:"mood"`
	Energy            *int           `json:"energy,omitempty"`
	SleepQuality      *int           `json:"sleep_quality,omitempty"`
	WeightKg          *float64       `json:"weight_kg,omitempty"`
	Notes             string         `json:"notes"`
}

type progressWriteResponse struct {
	Entry            progressEntryResponse `json:"entry"`
	XP               int                   `json:"xp"`
	Level            int                   `json:"level"`
	Rank             string                `json:"rank"`
	XPIntoLevel      int                   `json:"xp_into_level"`
	XPForNextLevel   int                   `json:"xp_for_next_level"`
	CurrentStreak    int                   `json:"current_streak"`
	ShieldsRemaining int                   `json:"shields_remaining"`
	XPGained         int                   `json:"xp_gained"`
	OldLevel         int                   `json:"old_level"`
	NewLevel         int                   `json:"new_level"`
	OldRank          string                `json:"old_rank"`
	NewRank          string                `json:"new_rank"`
}

// handleUpsertProgress is the single write path for a day's habit
// check-in. XP is granted EXCLUSIVELY here, computed server-side from the
// delta between the old and new row in the same transaction as the write.
func (s *Server) handleUpsertProgress(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	date := r.PathValue("date")
	if _, err := time.Parse("2006-01-02", date); err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}

	var req upsertProgressRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CompletedHabitIDs == nil {
		req.CompletedHabitIDs = []string{}
	}
	if req.Mood == "" {
		req.Mood = "Average"
	}
	if !validMoods[req.Mood] {
		writeError(w, http.StatusBadRequest, "mood must be one of Great, Good, Average, Bad")
		return
	}
	if req.LearningHours < 0 {
		writeError(w, http.StatusBadRequest, "learning_hours must not be negative")
		return
	}
	if req.Energy != nil && (*req.Energy < 1 || *req.Energy > 5) {
		writeError(w, http.StatusBadRequest, "energy must be between 1 and 5")
		return
	}
	if req.SleepQuality != nil && (*req.SleepQuality < 1 || *req.SleepQuality > 5) {
		writeError(w, http.StatusBadRequest, "sleep_quality must be between 1 and 5")
		return
	}
	if req.WeightKg != nil && (*req.WeightKg < 20 || *req.WeightKg > 400) {
		writeError(w, http.StatusBadRequest, "weight_kg must be between 20 and 400")
		return
	}
	for k, v := range req.HabitLogs {
		if k == "" || v < 0 {
			writeError(w, http.StatusBadRequest, "habit_logs must have valid non-negative values")
			return
		}
	}

	// Deduplicate completed habit IDs
	seenIDs := make(map[string]bool, len(req.CompletedHabitIDs))
	dedupedIDs := make([]string, 0, len(req.CompletedHabitIDs))
	for _, id := range req.CompletedHabitIDs {
		if id != "" && !seenIDs[id] {
			seenIDs[id] = true
			dedupedIDs = append(dedupedIDs, id)
		}
	}
	req.CompletedHabitIDs = dedupedIDs

	completedJSON, err := json.Marshal(req.CompletedHabitIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save progress")
		return
	}
	var habitLogsJSON any
	if len(req.HabitLogs) > 0 {
		b, marshalErr := json.Marshal(req.HabitLogs)
		if marshalErr != nil {
			writeError(w, http.StatusInternalServerError, "failed to save progress")
			return
		}
		habitLogsJSON = b
	}

	var resp progressWriteResponse
	txErr := withTx(r.Context(), s.pool, func(tx *Tx) error {
		var oldCompletedRaw []byte
		var oldLearningHours float64
		var oldEnergy, oldSleep *int
		var oldWeight *float64
		var oldHabitLogsRaw []byte
		existingErr := tx.QueryRow(r.Context(),
			`SELECT completed_habits, habit_logs, learning_hours, energy, sleep_quality, weight_kg
			 FROM daily_progress WHERE user_id = $1 AND date = $2`, userID, date).
			Scan(&oldCompletedRaw, &oldHabitLogsRaw, &oldLearningHours, &oldEnergy, &oldSleep, &oldWeight)
		if existingErr != nil && !errors.Is(existingErr, sql.ErrNoRows) {
			return fmt.Errorf("load existing progress: %w", existingErr)
		}

		var oldCompletedIDs []string
		if len(oldCompletedRaw) > 0 {
			_ = json.Unmarshal(oldCompletedRaw, &oldCompletedIDs)
		}

		// Preserve optional vitals if caller omits them (nil) during a quick habit toggle
		effectiveEnergy := req.Energy
		if effectiveEnergy == nil {
			effectiveEnergy = oldEnergy
		}
		effectiveSleep := req.SleepQuality
		if effectiveSleep == nil {
			effectiveSleep = oldSleep
		}
		effectiveWeight := req.WeightKg
		if effectiveWeight == nil {
			effectiveWeight = oldWeight
		}
		effectiveHabitLogs := habitLogsJSON
		if effectiveHabitLogs == nil && len(oldHabitLogsRaw) > 0 && string(oldHabitLogsRaw) != "null" && req.HabitLogs == nil {
			effectiveHabitLogs = oldHabitLogsRaw
		}

		preStreak, preErr := computeStreakWith(r.Context(), tx, userID, false)
		if preErr != nil {
			return preErr
		}

		var preXP int
		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&preXP); err != nil {
			return fmt.Errorf("load pre xp: %w", err)
		}
		oldLevel, _, _ := levelFromXP(preXP)
		oldRank := hunterRankFromLevel(oldLevel)

		newID := uuid.New().String()
		_, upsertErr := tx.Exec(r.Context(),
			`INSERT INTO daily_progress (id, user_id, date, completed_habits, habit_logs, learning_hours, mood, energy, sleep_quality, weight_kg, notes)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			 ON DUPLICATE KEY UPDATE
			   completed_habits = VALUES(completed_habits),
			   habit_logs = VALUES(habit_logs),
			   learning_hours = VALUES(learning_hours),
			   mood = VALUES(mood),
			   energy = VALUES(energy),
			   sleep_quality = VALUES(sleep_quality),
			   weight_kg = VALUES(weight_kg),
			   notes = VALUES(notes),
			   updated_at = now()`,
			newID, userID, date, completedJSON, effectiveHabitLogs, req.LearningHours, req.Mood, effectiveEnergy, effectiveSleep, effectiveWeight, nullableString(req.Notes))
		if upsertErr != nil {
			return fmt.Errorf("upsert progress: %w", upsertErr)
		}

		row := tx.QueryRow(r.Context(),
			`SELECT `+progressColumns+` FROM daily_progress WHERE user_id = $1 AND date = $2`,
			userID, date)
		entry, scanErr := scanProgressEntry(row)
		if scanErr != nil {
			return fmt.Errorf("scan progress entry: %w", scanErr)
		}

		habitXPMap := loadHabitXPMap(r.Context(), tx, userID)
		oldXPScore := computeProgressXP(oldCompletedIDs, oldLearningHours, habitXPMap)
		newXPScore := computeProgressXP(req.CompletedHabitIDs, req.LearningHours, habitXPMap)
		xpDelta := newXPScore - oldXPScore

		if _, updateErr := tx.Exec(r.Context(),
			`UPDATE users SET xp = GREATEST(0, xp + $2), updated_at = now() WHERE id = $1`,
			userID, xpDelta); updateErr != nil {
			return fmt.Errorf("update xp: %w", updateErr)
		}
		var newXP int
		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&newXP); err != nil {
			return fmt.Errorf("load new xp: %w", err)
		}

		if xpDelta > 0 {
			evID := uuid.New().String()
			_, _ = tx.Exec(r.Context(),
				`INSERT INTO xp_events (id, user_id, amount, source, source_id) VALUES ($1,$2,$3,'habit',$4)`,
				evID, userID, xpDelta, entry.ID)
		}

		streak, streakErr := computeStreakWith(r.Context(), tx, userID, true)
		if streakErr != nil {
			return streakErr
		}

		if newMilestones := streak.CurrentStreak/7 - preStreak.CurrentStreak/7; newMilestones > 0 {
			granted := maxStreakShields - streak.ShieldsRemaining
			if granted > newMilestones {
				granted = newMilestones
			}
			if granted > 0 {
				if _, err := tx.Exec(r.Context(),
					`UPDATE streak_shields SET shield_count = shield_count + $2, updated_at = now() WHERE user_id = $1`,
					userID, granted); err != nil {
					return fmt.Errorf("grant shield: %w", err)
				}
				streak.ShieldsRemaining += granted
			}
		}

		level, xpIntoLevel, xpForNextLevel := levelFromXP(newXP)
		newRank := hunterRankFromLevel(level)
		resp = progressWriteResponse{
			Entry: entry, XP: newXP, Level: level, Rank: newRank,
			XPIntoLevel: xpIntoLevel, XPForNextLevel: xpForNextLevel,
			CurrentStreak: streak.CurrentStreak, ShieldsRemaining: streak.ShieldsRemaining,
			XPGained: xpDelta, OldLevel: oldLevel, NewLevel: level,
			OldRank: oldRank, NewRank: newRank,
		}
		return nil
	})
	if txErr != nil {
		writeError(w, http.StatusInternalServerError, "failed to save progress")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteProgress(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	date := r.PathValue("date")

	var resp struct {
		XP               int `json:"xp"`
		Level            int `json:"level"`
		CurrentStreak    int `json:"current_streak"`
		ShieldsRemaining int `json:"shields_remaining"`
	}

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		var completedRaw []byte
		var learningHours float64
		delErr := tx.QueryRow(r.Context(),
			`SELECT completed_habits, learning_hours FROM daily_progress WHERE user_id = $1 AND date = $2`,
			userID, date).Scan(&completedRaw, &learningHours)
		if delErr != nil {
			if errors.Is(delErr, sql.ErrNoRows) {
				return errNotFound
			}
			return fmt.Errorf("load progress before delete: %w", delErr)
		}

		var completedIDs []string
		if len(completedRaw) > 0 {
			_ = json.Unmarshal(completedRaw, &completedIDs)
		}
		habitXPMap := loadHabitXPMap(r.Context(), tx, userID)
		xpDelta := -computeProgressXP(completedIDs, learningHours, habitXPMap)

		if _, err := tx.Exec(r.Context(),
			`DELETE FROM daily_progress WHERE user_id = $1 AND date = $2`, userID, date); err != nil {
			return fmt.Errorf("delete progress: %w", err)
		}

		if _, updateErr := tx.Exec(r.Context(),
			`UPDATE users SET xp = GREATEST(0, xp + $2), updated_at = now() WHERE id = $1`,
			userID, xpDelta); updateErr != nil {
			return fmt.Errorf("update xp: %w", updateErr)
		}
		var newXP int
		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&newXP); err != nil {
			return fmt.Errorf("load new xp: %w", err)
		}

		streak, streakErr := computeStreakWith(r.Context(), tx, userID, true)
		if streakErr != nil {
			return streakErr
		}

		level, _, _ := levelFromXP(newXP)
		resp.XP, resp.Level = newXP, level
		resp.CurrentStreak, resp.ShieldsRemaining = streak.CurrentStreak, streak.ShieldsRemaining
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "progress entry not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete progress")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
