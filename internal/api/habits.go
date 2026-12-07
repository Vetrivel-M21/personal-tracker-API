package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var validHabitTypes = map[string]bool{
	"boolean": true,
	"numeric": true,
	"timer":   true,
}

var validStatTypes = map[string]bool{
	"STR": true,
	"AGI": true,
	"VIT": true,
	"END": true,
}

type habitResponse struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Color         string  `json:"color"`
	Icon          string  `json:"icon"`
	Schedule      int16   `json:"schedule"`
	HabitType     string  `json:"habit_type"`
	TargetValue   int     `json:"target_value"`
	Unit          string  `json:"unit"`
	XPReward      int     `json:"xp_reward"`
	StatType      string  `json:"stat_type"`
	CurrentStreak int     `json:"current_streak"`
	BestStreak    int     `json:"best_streak"`
	ArchivedAt    *string `json:"archived_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
}

func isHabitScheduledForWeekday(schedule int16, weekday time.Weekday) bool {
	if schedule <= 0 {
		return true
	}
	// Go Weekday: Sunday=0, Monday=1 .. Saturday=6 -> ISO 1..7 -> bit 0..6
	isoDay := int(weekday)
	if isoDay == 0 {
		isoDay = 7
	}
	bit := int16(1 << (isoDay - 1))
	return (schedule & bit) != 0
}

func computePerHabitStreaks(ctx context.Context, db dbExecutor, userID string, habits []habitResponse) {
	if len(habits) == 0 {
		return
	}
	loc := loadUserLocation(ctx, db, userID)
	localToday := questDateTimeInLocation(time.Now(), loc)
	since := localToday.AddDate(0, 0, -365)

	rows, err := db.Query(ctx,
		`SELECT date, completed_habits FROM daily_progress
		 WHERE user_id = $1 AND date >= $2 ORDER BY date DESC`,
		userID, since.Format("2006-01-02"))
	if err != nil {
		return
	}
	defer rows.Close()

	completedByDate := make(map[string]map[string]bool)
	for rows.Next() {
		var d time.Time
		var raw []byte
		if err := rows.Scan(&d, &raw); err != nil {
			continue
		}
		var ids []string
		if err := json.Unmarshal(raw, &ids); err != nil {
			continue
		}
		set := make(map[string]bool, len(ids))
		for _, id := range ids {
			set[id] = true
		}
		completedByDate[d.Format("2006-01-02")] = set
	}

	todayStr := localToday.Format("2006-01-02")
	for i := range habits {
		h := &habits[i]
		createdDate := localToday.AddDate(0, 0, -365)
		if parsed, parseErr := time.Parse(time.RFC3339, h.CreatedAt); parseErr == nil {
			localCreated := parsed.In(loc)
			createdDate = time.Date(localCreated.Year(), localCreated.Month(), localCreated.Day(), 0, 0, 0, 0, loc)
		}

		// Current streak (walk backward from today; if today isn't completed yet, start checking from yesterday)
		current := 0
		cursor := localToday
		if set, ok := completedByDate[todayStr]; !ok || !set[h.ID] {
			cursor = cursor.AddDate(0, 0, -1)
		}
		for steps := 0; steps < 365; steps++ {
			if cursor.Before(createdDate) && steps > 0 {
				break
			}
			key := cursor.Format("2006-01-02")
			done := completedByDate[key][h.ID]
			scheduled := isHabitScheduledForWeekday(h.Schedule, cursor.Weekday())
			if done {
				current++
				cursor = cursor.AddDate(0, 0, -1)
				continue
			}
			if !scheduled {
				cursor = cursor.AddDate(0, 0, -1)
				continue
			}
			break
		}

		// Best streak across loaded window
		best := current
		running := 0
		for d := since; !d.After(localToday); d = d.AddDate(0, 0, 1) {
			key := d.Format("2006-01-02")
			done := completedByDate[key][h.ID]
			scheduled := isHabitScheduledForWeekday(h.Schedule, d.Weekday())
			if done {
				running++
				if running > best {
					best = running
				}
			} else if scheduled && key != todayStr {
				running = 0
			}
		}

		h.CurrentStreak = current
		h.BestStreak = best
	}
}

func (s *Server) handleListHabits(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	archivedFilter := "archived_at IS NULL"
	if r.URL.Query().Get("archived") == "true" {
		archivedFilter = "archived_at IS NOT NULL"
	}

	rows, err := s.pool.Query(r.Context(),
		`SELECT id, name, color, icon, schedule, habit_type, target_value, unit, xp_reward, stat_type, archived_at, created_at
		 FROM habits
		 WHERE user_id = $1 AND `+archivedFilter+` ORDER BY created_at`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load habits")
		return
	}
	defer rows.Close()

	habits := []habitResponse{}
	for rows.Next() {
		var h habitResponse
		var createdAt time.Time
		var archivedAt *time.Time
		if err := rows.Scan(&h.ID, &h.Name, &h.Color, &h.Icon, &h.Schedule, &h.HabitType, &h.TargetValue, &h.Unit, &h.XPReward, &h.StatType, &archivedAt, &createdAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load habits")
			return
		}
		h.CreatedAt = createdAt.Format(time.RFC3339)
		if archivedAt != nil {
			formatted := archivedAt.Format(time.RFC3339)
			h.ArchivedAt = &formatted
		}
		habits = append(habits, h)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load habits")
		return
	}

	computePerHabitStreaks(r.Context(), s.pool, userID, habits)
	writeJSON(w, http.StatusOK, habits)
}

type createHabitRequest struct {
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Icon        string  `json:"icon"`
	Schedule    *int16  `json:"schedule,omitempty"`
	HabitType   *string `json:"habit_type,omitempty"`
	TargetValue *int    `json:"target_value,omitempty"`
	Unit        *string `json:"unit,omitempty"`
	XPReward    *int    `json:"xp_reward,omitempty"`
	StatType    *string `json:"stat_type,omitempty"`
}

func (s *Server) handleCreateHabit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req createHabitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 50 {
		writeError(w, http.StatusBadRequest, "name must be 1-50 characters")
		return
	}
	color := req.Color
	if color == "" {
		color = "#22D3EE"
	}
	icon := req.Icon
	if icon == "" {
		icon = "check"
	}
	var schedule int16 = 127
	if req.Schedule != nil {
		schedule = *req.Schedule
	}
	habitType := "boolean"
	if req.HabitType != nil && strings.TrimSpace(*req.HabitType) != "" {
		ht := strings.ToLower(strings.TrimSpace(*req.HabitType))
		if !validHabitTypes[ht] {
			writeError(w, http.StatusBadRequest, "habit_type must be boolean, numeric, or timer")
			return
		}
		habitType = ht
	}
	targetValue := 1
	if req.TargetValue != nil {
		if *req.TargetValue < 1 || *req.TargetValue > 100000 {
			writeError(w, http.StatusBadRequest, "target_value must be between 1 and 100000")
			return
		}
		targetValue = *req.TargetValue
	}
	unit := ""
	if req.Unit != nil {
		u := strings.TrimSpace(*req.Unit)
		if len(u) > 24 {
			writeError(w, http.StatusBadRequest, "unit must be 24 characters or fewer")
			return
		}
		unit = u
	}
	xpReward := 10
	if req.XPReward != nil {
		if *req.XPReward < 5 || *req.XPReward > 50 {
			writeError(w, http.StatusBadRequest, "xp_reward must be between 5 and 50")
			return
		}
		xpReward = *req.XPReward
	}
	statType := "VIT"
	if req.StatType != nil && strings.TrimSpace(*req.StatType) != "" {
		st := strings.ToUpper(strings.TrimSpace(*req.StatType))
		if !validStatTypes[st] {
			writeError(w, http.StatusBadRequest, "stat_type must be STR, AGI, VIT, or END")
			return
		}
		statType = st
	}

	var h habitResponse
	h.ID = uuid.New().String()
	h.Name = name
	h.Color = color
	h.Icon = icon
	h.Schedule = schedule
	h.HabitType = habitType
	h.TargetValue = targetValue
	h.Unit = unit
	h.XPReward = xpReward
	h.StatType = statType
	now := time.Now().UTC()
	h.CreatedAt = now.Format(time.RFC3339)

	_, err := s.pool.Exec(r.Context(),
		`INSERT INTO habits (id, user_id, name, color, icon, schedule, habit_type, target_value, unit, xp_reward, stat_type, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		h.ID, userID, name, color, icon, schedule, habitType, targetValue, unit, xpReward, statType, now)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "a habit with this name already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create habit")
		return
	}

	writeJSON(w, http.StatusCreated, h)
}

type updateHabitRequest struct {
	Name        *string `json:"name"`
	Color       *string `json:"color"`
	Icon        *string `json:"icon"`
	Schedule    *int16  `json:"schedule"`
	HabitType   *string `json:"habit_type"`
	TargetValue *int    `json:"target_value"`
	Unit        *string `json:"unit"`
	XPReward    *int    `json:"xp_reward"`
	StatType    *string `json:"stat_type"`
}

func (s *Server) handleUpdateHabit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	id := r.PathValue("id")

	var req updateHabitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" || len(trimmed) > 50 {
			writeError(w, http.StatusBadRequest, "name must be 1-50 characters")
			return
		}
		req.Name = &trimmed
	}
	if req.HabitType != nil {
		ht := strings.ToLower(strings.TrimSpace(*req.HabitType))
		if !validHabitTypes[ht] {
			writeError(w, http.StatusBadRequest, "habit_type must be boolean, numeric, or timer")
			return
		}
		req.HabitType = &ht
	}
	if req.TargetValue != nil && (*req.TargetValue < 1 || *req.TargetValue > 100000) {
		writeError(w, http.StatusBadRequest, "target_value must be between 1 and 100000")
		return
	}
	if req.Unit != nil {
		u := strings.TrimSpace(*req.Unit)
		if len(u) > 24 {
			writeError(w, http.StatusBadRequest, "unit must be 24 characters or fewer")
			return
		}
		req.Unit = &u
	}
	if req.XPReward != nil && (*req.XPReward < 5 || *req.XPReward > 50) {
		writeError(w, http.StatusBadRequest, "xp_reward must be between 5 and 50")
		return
	}
	if req.StatType != nil {
		st := strings.ToUpper(strings.TrimSpace(*req.StatType))
		if !validStatTypes[st] {
			writeError(w, http.StatusBadRequest, "stat_type must be STR, AGI, VIT, or END")
			return
		}
		req.StatType = &st
	}

	tag, err := s.pool.Exec(r.Context(),
		`UPDATE habits SET
		   name = COALESCE($3, name),
		   color = COALESCE($4, color),
		   icon = COALESCE($5, icon),
		   schedule = COALESCE($6, schedule),
		   habit_type = COALESCE($7, habit_type),
		   target_value = COALESCE($8, target_value),
		   unit = COALESCE($9, unit),
		   xp_reward = COALESCE($10, xp_reward),
		   stat_type = COALESCE($11, stat_type)
		 WHERE id = $1 AND user_id = $2`,
		id, userID, req.Name, req.Color, req.Icon, req.Schedule, req.HabitType, req.TargetValue, req.Unit, req.XPReward, req.StatType)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "a habit with this name already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update habit")
		return
	}
	if rowsAffected(tag) == 0 {
		writeError(w, http.StatusNotFound, "habit not found")
		return
	}

	var h habitResponse
	var createdAt time.Time
	var archivedAt *time.Time
	if err := s.pool.QueryRow(r.Context(),
		`SELECT id, name, color, icon, schedule, habit_type, target_value, unit, xp_reward, stat_type, archived_at, created_at
		 FROM habits WHERE id = $1 AND user_id = $2`,
		id, userID).Scan(&h.ID, &h.Name, &h.Color, &h.Icon, &h.Schedule, &h.HabitType, &h.TargetValue, &h.Unit, &h.XPReward, &h.StatType, &archivedAt, &createdAt); err != nil {
		writeError(w, http.StatusNotFound, "habit not found")
		return
	}
	h.CreatedAt = createdAt.Format(time.RFC3339)
	if archivedAt != nil {
		formatted := archivedAt.Format(time.RFC3339)
		h.ArchivedAt = &formatted
	}

	writeJSON(w, http.StatusOK, h)
}

// handleDeleteHabit archives rather than hard-deletes, so a habit's name/icon
// stay resolvable for anyone looking back at old logged progress that still
// references its id.
func (s *Server) handleDeleteHabit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	id := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(),
		`UPDATE habits SET archived_at = now() WHERE id = $1 AND user_id = $2 AND archived_at IS NULL`,
		id, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete habit")
		return
	}
	if rowsAffected(tag) == 0 {
		writeError(w, http.StatusNotFound, "habit not found")
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) handleRestoreHabit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	id := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(),
		`UPDATE habits SET archived_at = NULL WHERE id = $1 AND user_id = $2 AND archived_at IS NOT NULL`,
		id, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to restore habit")
		return
	}
	if rowsAffected(tag) == 0 {
		writeError(w, http.StatusNotFound, "archived habit not found")
		return
	}

	var h habitResponse
	var createdAt time.Time
	if err := s.pool.QueryRow(r.Context(),
		`SELECT id, name, color, icon, schedule, habit_type, target_value, unit, xp_reward, stat_type, created_at
		 FROM habits WHERE id = $1 AND user_id = $2`,
		id, userID).Scan(&h.ID, &h.Name, &h.Color, &h.Icon, &h.Schedule, &h.HabitType, &h.TargetValue, &h.Unit, &h.XPReward, &h.StatType, &createdAt); err != nil {
		writeError(w, http.StatusNotFound, "archived habit not found")
		return
	}
	h.CreatedAt = createdAt.Format(time.RFC3339)

	writeJSON(w, http.StatusOK, h)
}
