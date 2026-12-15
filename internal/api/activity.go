package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultStepGoal          = 8000
	defaultActiveGoalMinutes = 30
)

type activityDayResponse struct {
	Date              string `json:"date"`
	Steps             int    `json:"steps"`
	StepGoal          int    `json:"step_goal"`
	ActiveMinutes     int    `json:"active_minutes"`
	ActiveGoalMinutes int    `json:"active_goal_minutes"`
	DistanceMeters    int    `json:"distance_meters"`
	CaloriesKcal      int    `json:"calories_kcal"`
	Source            string `json:"source"`
	StepGoalMet       bool   `json:"step_goal_met"`
	ActiveGoalMet     bool   `json:"active_goal_met"`
}

type activitySummaryResponse struct {
	Days                []activityDayResponse `json:"days"`
	TotalSteps          int                   `json:"total_steps"`
	AvgSteps            int                   `json:"avg_steps"`
	TotalActiveMinutes  int                   `json:"total_active_minutes"`
	AvgActiveMinutes    int                   `json:"avg_active_minutes"`
	TotalDistanceMeters int                   `json:"total_distance_meters"`
	TotalCaloriesKcal   int                   `json:"total_calories_kcal"`
	GoalsMetDays        int                   `json:"goals_met_days"`
	StepGoal            int                   `json:"step_goal"`
	ActiveGoalMinutes   int                   `json:"active_goal_minutes"`
}

type upsertActivityRequest struct {
	Date           string `json:"date"`
	Steps          int    `json:"steps"`
	ActiveMinutes  int    `json:"active_minutes"`
	DistanceMeters int    `json:"distance_meters"`
	CaloriesKcal   int    `json:"calories_kcal"`
	Source         string `json:"source"`
}

type updateActivityGoalsRequest struct {
	StepGoal          int `json:"step_goal"`
	ActiveGoalMinutes int `json:"active_goal_minutes"`
}

func parseActivityDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Now().UTC().Format("2006-01-02"), nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return "", errors.New("date must be in YYYY-MM-DD format")
	}
	return parsed.Format("2006-01-02"), nil
}

func (s *Server) loadUserActivityGoals(ctx context.Context, userID string) (int, int, error) {
	var stepGoal, activeGoal int
	err := s.pool.QueryRow(ctx,
		`SELECT step_goal, active_goal_minutes FROM user_activity_goals WHERE user_id = $1`,
		userID,
	).Scan(&stepGoal, &activeGoal)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultStepGoal, defaultActiveGoalMinutes, nil
	}
	if err != nil {
		return 0, 0, err
	}
	if stepGoal <= 0 {
		stepGoal = defaultStepGoal
	}
	if activeGoal <= 0 {
		activeGoal = defaultActiveGoalMinutes
	}
	return stepGoal, activeGoal, nil
}

func (s *Server) handleGetTodayActivity(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	dateStr, err := parseActivityDate(r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	stepGoal, activeGoal, err := s.loadUserActivityGoals(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load activity goals")
		return
	}

	resp := activityDayResponse{
		Date:              dateStr,
		StepGoal:          stepGoal,
		ActiveGoalMinutes: activeGoal,
		Source:            "sensor",
	}

	err = s.pool.QueryRow(r.Context(),
		`SELECT steps, step_goal, active_minutes, active_goal_minutes,
		        distance_meters, calories_kcal, source
		 FROM daily_activity
		 WHERE user_id = $1 AND activity_date = $2`,
		userID, dateStr,
	).Scan(
		&resp.Steps,
		&resp.StepGoal,
		&resp.ActiveMinutes,
		&resp.ActiveGoalMinutes,
		&resp.DistanceMeters,
		&resp.CaloriesKcal,
		&resp.Source,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "failed to load activity")
		return
	}

	resp.StepGoalMet = resp.Steps >= resp.StepGoal
	resp.ActiveGoalMet = resp.ActiveMinutes >= resp.ActiveGoalMinutes
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleUpsertTodayActivity(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req upsertActivityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	dateStr, err := parseActivityDate(req.Date)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Steps < 0 || req.Steps > 250000 {
		writeError(w, http.StatusBadRequest, "steps must be between 0 and 250000")
		return
	}
	if req.ActiveMinutes < 0 || req.ActiveMinutes > 1440 {
		writeError(w, http.StatusBadRequest, "active_minutes must be between 0 and 1440")
		return
	}
	if req.DistanceMeters < 0 || req.CaloriesKcal < 0 {
		writeError(w, http.StatusBadRequest, "distance_meters and calories_kcal cannot be negative")
		return
	}

	source := strings.ToLower(strings.TrimSpace(req.Source))
	if source != "manual" {
		source = "sensor"
	}

	distanceMeters := req.DistanceMeters
	if distanceMeters == 0 && req.Steps > 0 {
		distanceMeters = int(float64(req.Steps) * 0.76)
	}
	caloriesKcal := req.CaloriesKcal
	if caloriesKcal == 0 && req.Steps > 0 {
		caloriesKcal = int(float64(req.Steps) * 0.04)
	}

	stepGoal, activeGoal, err := s.loadUserActivityGoals(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load activity goals")
		return
	}

	// Keep sensor syncs monotonic unless explicitly entered manually.
	query := `
		INSERT INTO daily_activity (
			id, user_id, activity_date, steps, step_goal,
			active_minutes, active_goal_minutes, distance_meters, calories_kcal, source
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON DUPLICATE KEY UPDATE
			steps = GREATEST(steps, VALUES(steps)),
			step_goal = VALUES(step_goal),
			active_minutes = GREATEST(active_minutes, VALUES(active_minutes)),
			active_goal_minutes = VALUES(active_goal_minutes),
			distance_meters = GREATEST(distance_meters, VALUES(distance_meters)),
			calories_kcal = GREATEST(calories_kcal, VALUES(calories_kcal)),
			source = VALUES(source)
	`
	if source == "manual" {
		query = `
			INSERT INTO daily_activity (
				id, user_id, activity_date, steps, step_goal,
				active_minutes, active_goal_minutes, distance_meters, calories_kcal, source
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			ON DUPLICATE KEY UPDATE
				steps = VALUES(steps),
				step_goal = VALUES(step_goal),
				active_minutes = VALUES(active_minutes),
				active_goal_minutes = VALUES(active_goal_minutes),
				distance_meters = VALUES(distance_meters),
				calories_kcal = VALUES(calories_kcal),
				source = VALUES(source)
		`
	}

	if _, err := s.pool.Exec(r.Context(), query,
		uuid.NewString(), userID, dateStr, req.Steps, stepGoal,
		req.ActiveMinutes, activeGoal, distanceMeters, caloriesKcal, source,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save activity")
		return
	}

	var resp activityDayResponse
	resp.Date = dateStr
	if err := s.pool.QueryRow(r.Context(),
		`SELECT steps, step_goal, active_minutes, active_goal_minutes,
		        distance_meters, calories_kcal, source
		 FROM daily_activity
		 WHERE user_id = $1 AND activity_date = $2`,
		userID, dateStr,
	).Scan(
		&resp.Steps,
		&resp.StepGoal,
		&resp.ActiveMinutes,
		&resp.ActiveGoalMinutes,
		&resp.DistanceMeters,
		&resp.CaloriesKcal,
		&resp.Source,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload activity")
		return
	}
	resp.StepGoalMet = resp.Steps >= resp.StepGoal
	resp.ActiveGoalMet = resp.ActiveMinutes >= resp.ActiveGoalMinutes
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetActivitySummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	daysCount := 7
	if rawDays := strings.TrimSpace(r.URL.Query().Get("days")); rawDays != "" {
		parsed, err := strconv.Atoi(rawDays)
		if err != nil || (parsed != 7 && parsed != 14 && parsed != 30) {
			writeError(w, http.StatusBadRequest, "days must be 7, 14, or 30")
			return
		}
		daysCount = parsed
	}

	endDateStr, err := parseActivityDate(r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	endDate, _ := time.Parse("2006-01-02", endDateStr)
	startDate := endDate.AddDate(0, 0, -(daysCount - 1))
	startDateStr := startDate.Format("2006-01-02")

	stepGoal, activeGoal, err := s.loadUserActivityGoals(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load activity goals")
		return
	}

	rows, err := s.pool.Query(r.Context(),
		`SELECT activity_date, steps, step_goal, active_minutes, active_goal_minutes,
		        distance_meters, calories_kcal, source
		 FROM daily_activity
		 WHERE user_id = $1 AND activity_date >= $2 AND activity_date <= $3
		 ORDER BY activity_date ASC`,
		userID, startDateStr, endDateStr,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load activity summary")
		return
	}
	defer rows.Close()

	byDate := make(map[string]activityDayResponse, daysCount)
	for rows.Next() {
		var d time.Time
		var item activityDayResponse
		if err := rows.Scan(
			&d, &item.Steps, &item.StepGoal, &item.ActiveMinutes, &item.ActiveGoalMinutes,
			&item.DistanceMeters, &item.CaloriesKcal, &item.Source,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan activity summary")
			return
		}
		key := d.Format("2006-01-02")
		item.Date = key
		item.StepGoalMet = item.Steps >= item.StepGoal
		item.ActiveGoalMet = item.ActiveMinutes >= item.ActiveGoalMinutes
		byDate[key] = item
	}

	summary := activitySummaryResponse{
		Days:              make([]activityDayResponse, 0, daysCount),
		StepGoal:          stepGoal,
		ActiveGoalMinutes: activeGoal,
	}

	for i := 0; i < daysCount; i++ {
		dayKey := startDate.AddDate(0, 0, i).Format("2006-01-02")
		item, ok := byDate[dayKey]
		if !ok {
			item = activityDayResponse{
				Date:              dayKey,
				StepGoal:          stepGoal,
				ActiveGoalMinutes: activeGoal,
				Source:            "sensor",
			}
		}
		summary.Days = append(summary.Days, item)
		summary.TotalSteps += item.Steps
		summary.TotalActiveMinutes += item.ActiveMinutes
		summary.TotalDistanceMeters += item.DistanceMeters
		summary.TotalCaloriesKcal += item.CaloriesKcal
		if item.StepGoalMet {
			summary.GoalsMetDays++
		}
	}

	summary.AvgSteps = summary.TotalSteps / daysCount
	summary.AvgActiveMinutes = summary.TotalActiveMinutes / daysCount
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleUpdateActivityGoals(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req updateActivityGoalsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.StepGoal < 1000 || req.StepGoal > 50000 {
		writeError(w, http.StatusBadRequest, "step_goal must be between 1000 and 50000")
		return
	}
	if req.ActiveGoalMinutes < 5 || req.ActiveGoalMinutes > 300 {
		writeError(w, http.StatusBadRequest, "active_goal_minutes must be between 5 and 300")
		return
	}

	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO user_activity_goals (user_id, step_goal, active_goal_minutes)
		 VALUES ($1, $2, $3)
		 ON DUPLICATE KEY UPDATE
			step_goal = VALUES(step_goal),
			active_goal_minutes = VALUES(active_goal_minutes)`,
		userID, req.StepGoal, req.ActiveGoalMinutes,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save activity goals")
		return
	}

	todayStr := time.Now().UTC().Format("2006-01-02")
	_, _ = s.pool.Exec(r.Context(),
		`UPDATE daily_activity
		 SET step_goal = $1, active_goal_minutes = $2
		 WHERE user_id = $3 AND activity_date = $4`,
		req.StepGoal, req.ActiveGoalMinutes, userID, todayStr,
	)

	writeJSON(w, http.StatusOK, map[string]any{
		"step_goal":           req.StepGoal,
		"active_goal_minutes": req.ActiveGoalMinutes,
	})
}

