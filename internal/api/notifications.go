package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	fcm "google.golang.org/api/fcm/v1"
	"google.golang.org/api/option"
)

const defaultNotificationChannelID = "eranker_system_channel"

type NotificationPreferencesResponse struct {
	PushEnabled            bool   `json:"push_enabled"`
	MorningWakeupEnabled   bool   `json:"morning_wakeup_enabled"`
	MorningWakeupTime      string `json:"morning_wakeup_time"`
	WorkoutReminderEnabled bool   `json:"workout_reminder_enabled"`
	WorkoutReminderTime    string `json:"workout_reminder_time"`
	HabitReminderEnabled   bool   `json:"habit_reminder_enabled"`
	HabitReminderTime      string `json:"habit_reminder_time"`
	StreakAlertEnabled     bool   `json:"streak_alert_enabled"`
	StreakAlertTime        string `json:"streak_alert_time"`
	SocialEnabled          bool   `json:"social_enabled"`
	QuietStart             string `json:"quiet_start"`
	QuietEnd               string `json:"quiet_end"`
}

func defaultNotificationPreferences() NotificationPreferencesResponse {
	return NotificationPreferencesResponse{
		PushEnabled:            true,
		MorningWakeupEnabled:   true,
		MorningWakeupTime:      "07:30",
		WorkoutReminderEnabled: true,
		WorkoutReminderTime:    "18:00",
		HabitReminderEnabled:   true,
		HabitReminderTime:      "20:00",
		StreakAlertEnabled:     true,
		StreakAlertTime:        "21:00",
		SocialEnabled:          true,
		QuietStart:             "22:30",
		QuietEnd:               "06:30",
	}
}

type upsertDeviceTokenRequest struct {
	FCMToken    string `json:"fcm_token"`
	Platform    string `json:"platform"`
	DeviceLabel string `json:"device_label"`
	AppVersion  string `json:"app_version"`
}

type deleteDeviceTokenRequest struct {
	FCMToken string `json:"fcm_token"`
}

type updateNotificationPreferencesRequest struct {
	PushEnabled            *bool   `json:"push_enabled"`
	MorningWakeupEnabled   *bool   `json:"morning_wakeup_enabled"`
	MorningWakeupTime      *string `json:"morning_wakeup_time"`
	WorkoutReminderEnabled *bool   `json:"workout_reminder_enabled"`
	WorkoutReminderTime    *string `json:"workout_reminder_time"`
	HabitReminderEnabled   *bool   `json:"habit_reminder_enabled"`
	HabitReminderTime      *string `json:"habit_reminder_time"`
	StreakAlertEnabled     *bool   `json:"streak_alert_enabled"`
	StreakAlertTime        *string `json:"streak_alert_time"`
	SocialEnabled          *bool   `json:"social_enabled"`
	QuietStart             *string `json:"quiet_start"`
	QuietEnd               *string `json:"quiet_end"`
}

type fcmClientManager struct {
	once    sync.Once
	service *fcm.Service
	initErr error
}

func (s *Server) getFCMService(ctx context.Context) (*fcm.Service, error) {
	if s.fcmMgr == nil {
		return nil, errors.New("fcm manager not initialized")
	}
	s.fcmMgr.once.Do(func() {
		credJSON := strings.TrimSpace(s.cfg.FirebaseCredentialsJSON)
		credFile := strings.TrimSpace(s.cfg.FirebaseCredentialsFile)
		if credJSON == "" && credFile == "" {
			s.fcmMgr.initErr = errors.New("firebase credentials not configured")
			return
		}
		var opt option.ClientOption
		if credJSON != "" {
			opt = option.WithCredentialsJSON([]byte(credJSON))
		} else {
			opt = option.WithCredentialsFile(credFile)
		}
		svc, err := fcm.NewService(ctx, opt)
		if err != nil {
			s.fcmMgr.initErr = err
			return
		}
		s.fcmMgr.service = svc
	})
	return s.fcmMgr.service, s.fcmMgr.initErr
}

func (s *Server) isFCMConfigured() bool {
	return strings.TrimSpace(s.cfg.FirebaseCredentialsJSON) != "" ||
		strings.TrimSpace(s.cfg.FirebaseCredentialsFile) != ""
}

func parseHHMMMinutes(hhmm string) (int, bool) {
	hhmm = strings.TrimSpace(hhmm)
	if len(hhmm) != 5 || hhmm[2] != ':' {
		return 0, false
	}
	h, err1 := strconv.Atoi(hhmm[:2])
	m, err2 := strconv.Atoi(hhmm[3:])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func isWithinQuietHours(nowMin, startMin, endMin int) bool {
	if startMin == endMin {
		return false
	}
	if startMin > endMin {
		// Overnight quiet span, e.g. 22:30 -> 06:30
		return nowMin >= startMin || nowMin < endMin
	}
	return nowMin >= startMin && nowMin < endMin
}

func isScheduledMinuteWindow(nowMin, targetMin, windowMin int) bool {
	diff := nowMin - targetMin
	if diff < 0 {
		diff += 24 * 60
	}
	return diff >= 0 && diff < windowMin
}

func loadNotificationPreferences(ctx context.Context, db dbExecutor, userID string) (NotificationPreferencesResponse, error) {
	prefs := defaultNotificationPreferences()
	err := db.QueryRow(ctx,
		`SELECT push_enabled, morning_wakeup_enabled, morning_wakeup_time,
		        workout_reminder_enabled, workout_reminder_time,
		        habit_reminder_enabled, habit_reminder_time,
		        streak_alert_enabled, streak_alert_time,
		        social_enabled, quiet_start, quiet_end
		 FROM notification_preferences WHERE user_id = $1`, userID).
		Scan(
			&prefs.PushEnabled, &prefs.MorningWakeupEnabled, &prefs.MorningWakeupTime,
			&prefs.WorkoutReminderEnabled, &prefs.WorkoutReminderTime,
			&prefs.HabitReminderEnabled, &prefs.HabitReminderTime,
			&prefs.StreakAlertEnabled, &prefs.StreakAlertTime,
			&prefs.SocialEnabled, &prefs.QuietStart, &prefs.QuietEnd,
		)
	if errors.Is(err, sql.ErrNoRows) {
		return prefs, nil
	}
	if err != nil {
		return prefs, err
	}
	return prefs, nil
}

func (s *Server) handleUpsertDeviceToken(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req upsertDeviceTokenRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	token := strings.TrimSpace(req.FCMToken)
	if token == "" || len(token) > 512 {
		writeError(w, http.StatusBadRequest, "valid fcm_token is required")
		return
	}
	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if platform != "android" && platform != "ios" && platform != "web" {
		platform = "android"
	}
	label := strings.TrimSpace(req.DeviceLabel)
	if len(label) > 100 {
		label = label[:100]
	}
	appVer := strings.TrimSpace(req.AppVersion)
	if len(appVer) > 32 {
		appVer = appVer[:32]
	}

	id := uuid.NewString()
	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO user_device_tokens (id, user_id, fcm_token, platform, device_label, app_version, last_seen_at)
		 VALUES ($1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP(6))
		 ON DUPLICATE KEY UPDATE
		   user_id = VALUES(user_id),
		   platform = VALUES(platform),
		   device_label = VALUES(device_label),
		   app_version = VALUES(app_version),
		   last_seen_at = CURRENT_TIMESTAMP(6)`,
		id, userID, token, platform, nullableTrimmed(label), nullableTrimmed(appVer),
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to register device token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"status": "registered"})
}

func nullableTrimmed(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func (s *Server) handleDeleteDeviceToken(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	token := strings.TrimSpace(r.URL.Query().Get("fcm_token"))
	if token == "" && r.Body != nil {
		var req deleteDeviceTokenRequest
		if err := decodeJSON(r, &req); err == nil {
			token = strings.TrimSpace(req.FCMToken)
		}
	}
	if token == "" {
		writeError(w, http.StatusBadRequest, "fcm_token is required")
		return
	}

	if _, err := s.pool.Exec(r.Context(),
		`DELETE FROM user_device_tokens WHERE user_id = $1 AND fcm_token = $2`,
		userID, token,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove device token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"status": "removed"})
}

func (s *Server) handleGetNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	prefs, err := loadNotificationPreferences(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load notification preferences")
		return
	}
	writeJSON(w, http.StatusOK, prefs)
}

func (s *Server) handlePutNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	var req updateNotificationPreferencesRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	prefs, err := loadNotificationPreferences(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load notification preferences")
		return
	}

	applyTime := func(ptr *string, target *string, field string) error {
		if ptr == nil {
			return nil
		}
		v := strings.TrimSpace(*ptr)
		if _, ok := parseHHMMMinutes(v); !ok {
			return fmt.Errorf("%s must be HH:MM (24-hour format)", field)
		}
		*target = v
		return nil
	}

	prevMorning := prefs.MorningWakeupTime
	prevWorkout := prefs.WorkoutReminderTime
	prevHabit := prefs.HabitReminderTime
	prevStreak := prefs.StreakAlertTime

	if req.PushEnabled != nil {
		prefs.PushEnabled = *req.PushEnabled
	}
	if req.MorningWakeupEnabled != nil {
		prefs.MorningWakeupEnabled = *req.MorningWakeupEnabled
	}
	if err := applyTime(req.MorningWakeupTime, &prefs.MorningWakeupTime, "morning_wakeup_time"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WorkoutReminderEnabled != nil {
		prefs.WorkoutReminderEnabled = *req.WorkoutReminderEnabled
	}
	if err := applyTime(req.WorkoutReminderTime, &prefs.WorkoutReminderTime, "workout_reminder_time"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.HabitReminderEnabled != nil {
		prefs.HabitReminderEnabled = *req.HabitReminderEnabled
	}
	if err := applyTime(req.HabitReminderTime, &prefs.HabitReminderTime, "habit_reminder_time"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.StreakAlertEnabled != nil {
		prefs.StreakAlertEnabled = *req.StreakAlertEnabled
	}
	if err := applyTime(req.StreakAlertTime, &prefs.StreakAlertTime, "streak_alert_time"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.SocialEnabled != nil {
		prefs.SocialEnabled = *req.SocialEnabled
	}
	if err := applyTime(req.QuietStart, &prefs.QuietStart, "quiet_start"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := applyTime(req.QuietEnd, &prefs.QuietEnd, "quiet_end"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO notification_preferences (
		   user_id, push_enabled, morning_wakeup_enabled, morning_wakeup_time,
		   workout_reminder_enabled, workout_reminder_time,
		   habit_reminder_enabled, habit_reminder_time,
		   streak_alert_enabled, streak_alert_time,
		   social_enabled, quiet_start, quiet_end
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		 ON DUPLICATE KEY UPDATE
		   push_enabled = VALUES(push_enabled),
		   morning_wakeup_enabled = VALUES(morning_wakeup_enabled),
		   morning_wakeup_time = VALUES(morning_wakeup_time),
		   workout_reminder_enabled = VALUES(workout_reminder_enabled),
		   workout_reminder_time = VALUES(workout_reminder_time),
		   habit_reminder_enabled = VALUES(habit_reminder_enabled),
		   habit_reminder_time = VALUES(habit_reminder_time),
		   streak_alert_enabled = VALUES(streak_alert_enabled),
		   streak_alert_time = VALUES(streak_alert_time),
		   social_enabled = VALUES(social_enabled),
		   quiet_start = VALUES(quiet_start),
		   quiet_end = VALUES(quiet_end)`,
		userID, prefs.PushEnabled, prefs.MorningWakeupEnabled, prefs.MorningWakeupTime,
		prefs.WorkoutReminderEnabled, prefs.WorkoutReminderTime,
		prefs.HabitReminderEnabled, prefs.HabitReminderTime,
		prefs.StreakAlertEnabled, prefs.StreakAlertTime,
		prefs.SocialEnabled, prefs.QuietStart, prefs.QuietEnd,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save notification preferences")
		return
	}

	var resetTypes []string
	if prefs.MorningWakeupTime != prevMorning {
		resetTypes = append(resetTypes, "morning_wakeup")
	}
	if prefs.WorkoutReminderTime != prevWorkout {
		resetTypes = append(resetTypes, "workout_session")
	}
	if prefs.HabitReminderTime != prevHabit {
		resetTypes = append(resetTypes, "habit_sweep")
	}
	if prefs.StreakAlertTime != prevStreak {
		resetTypes = append(resetTypes, "streak_risk")
	}
	for _, nt := range resetTypes {
		_, _ = s.pool.Exec(r.Context(),
			`DELETE FROM notification_deliveries WHERE user_id = $1 AND notif_type = $2 AND local_date >= DATE_SUB(CURDATE(), INTERVAL 1 DAY)`,
			userID, nt,
		)
	}

	writeJSON(w, http.StatusOK, prefs)
}

func (s *Server) handleTestNotification(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	sent, err := s.sendPushToUser(
		r.Context(),
		userID,
		"SYSTEM LINK VERIFIED",
		"E-Ranker push alerts are active on this device.",
		map[string]string{
			"type":  "test",
			"route": "home",
		},
	)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"sent":           sent,
			"fcm_configured": s.isFCMConfigured(),
			"warning":        err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sent":           sent,
		"fcm_configured": s.isFCMConfigured(),
	})
}

func (s *Server) sendPushToUser(ctx context.Context, userID, title, body string, data map[string]string) (int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT fcm_token FROM user_device_tokens WHERE user_id = $1`, userID)
	if err != nil {
		return 0, err
	}
	var tokens []string
	for rows.Next() {
		var tok string
		if scanErr := rows.Scan(&tok); scanErr == nil && tok != "" {
			tokens = append(tokens, tok)
		}
	}
	rows.Close()

	if len(tokens) == 0 {
		return 0, nil
	}

	svc, err := s.getFCMService(ctx)
	if err != nil {
		return 0, err
	}

	parent := "projects/" + s.cfg.FirebaseProjectID
	sentCount := 0
	for _, tok := range tokens {
		msg := &fcm.SendMessageRequest{
			Message: &fcm.Message{
				Token: tok,
				Notification: &fcm.Notification{
					Title: title,
					Body:  body,
				},
				Data: data,
				Android: &fcm.AndroidConfig{
					Priority: "HIGH",
					Notification: &fcm.AndroidNotification{
						ChannelId: defaultNotificationChannelID,
					},
				},
			},
		}
		if _, sendErr := svc.Projects.Messages.Send(parent, msg).Context(ctx).Do(); sendErr != nil {
			errLower := strings.ToLower(sendErr.Error())
			if strings.Contains(errLower, "unregistered") ||
				strings.Contains(errLower, "requested entity was not found") ||
				strings.Contains(errLower, "registration-token-not-registered") {
				_, _ = s.pool.Exec(ctx, `DELETE FROM user_device_tokens WHERE fcm_token = $1`, tok)
			} else {
				log.Printf("fcm send to user %s failed: %v", userID, sendErr)
			}
			continue
		}
		sentCount++
	}
	return sentCount, nil
}

// NotifyKudos sends an asynchronous push notification when another hunter sends kudos.
func (s *Server) NotifyKudos(targetUserID, senderDisplayName string) {
	if !s.isFCMConfigured() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	prefs, err := loadNotificationPreferences(ctx, s.pool, targetUserID)
	if err != nil || !prefs.PushEnabled || !prefs.SocialEnabled {
		return
	}

	var tz string
	_ = s.pool.QueryRow(ctx, `SELECT timezone FROM users WHERE id = $1`, targetUserID).Scan(&tz)
	loc, locErr := time.LoadLocation(strings.TrimSpace(tz))
	if locErr != nil {
		loc = time.UTC
	}
	nowLocal := time.Now().In(loc)
	nowMin := nowLocal.Hour()*60 + nowLocal.Minute()
	if qStart, ok1 := parseHHMMMinutes(prefs.QuietStart); ok1 {
		if qEnd, ok2 := parseHHMMMinutes(prefs.QuietEnd); ok2 {
			if isWithinQuietHours(nowMin, qStart, qEnd) {
				return
			}
		}
	}

	sender := strings.TrimSpace(senderDisplayName)
	if sender == "" {
		sender = "A fellow Hunter"
	}
	_, _ = s.sendPushToUser(
		ctx,
		targetUserID,
		"HUNTER KUDOS RECEIVED",
		fmt.Sprintf("%s acknowledged your daily discipline.", sender),
		map[string]string{
			"type":  "kudos",
			"route": "community",
		},
	)
}

func (s *Server) tryRecordNotificationDelivery(ctx context.Context, userID, notifType, localDate string) bool {
	res, err := s.pool.Exec(ctx,
		`INSERT IGNORE INTO notification_deliveries (id, user_id, notif_type, local_date)
		 VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), userID, notifType, localDate,
	)
	if err != nil {
		return false
	}
	affected, err := res.RowsAffected()
	return err == nil && affected > 0
}

// RunNotificationCycle evaluates due scheduled notifications across users with registered FCM tokens.
func (s *Server) RunNotificationCycle(ctx context.Context) error {
	if !s.isFCMConfigured() {
		return nil
	}

	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT u.id, u.display_name, u.timezone, up.training_weekdays
		 FROM users u
		 JOIN user_device_tokens t ON t.user_id = u.id
		 LEFT JOIN user_profiles up ON up.user_id = u.id`)
	if err != nil {
		return err
	}

	type candidate struct {
		userID           string
		displayName      string
		timezone         string
		trainingWeekdays []int
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		var rawWeekdays []byte
		if scanErr := rows.Scan(&c.userID, &c.displayName, &c.timezone, &rawWeekdays); scanErr == nil {
			if len(rawWeekdays) > 0 {
				_ = json.Unmarshal(rawWeekdays, &c.trainingWeekdays)
			}
			candidates = append(candidates, c)
		}
	}
	rows.Close()

	nowUTC := time.Now().UTC()
	for _, c := range candidates {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.evaluateUserNotifications(ctx, c.userID, c.timezone, c.trainingWeekdays, nowUTC)
	}
	return nil
}

func (s *Server) evaluateUserNotifications(ctx context.Context, userID, tz string, trainingWeekdays []int, nowUTC time.Time) {
	prefs, err := loadNotificationPreferences(ctx, s.pool, userID)
	if err != nil || !prefs.PushEnabled {
		return
	}

	loc, err := time.LoadLocation(strings.TrimSpace(tz))
	if err != nil {
		loc = time.UTC
	}
	nowLocal := nowUTC.In(loc)
	localDate := nowLocal.Format("2006-01-02")
	nowMin := nowLocal.Hour()*60 + nowLocal.Minute()

	if qStart, ok1 := parseHHMMMinutes(prefs.QuietStart); ok1 {
		if qEnd, ok2 := parseHHMMMinutes(prefs.QuietEnd); ok2 {
			if isWithinQuietHours(nowMin, qStart, qEnd) {
				return
			}
		}
	}

	isoWeekday := int(nowLocal.Weekday())
	if isoWeekday == 0 {
		isoWeekday = 7
	}

	// 1. Morning Wakeup Briefing
	if prefs.MorningWakeupEnabled {
		if targetMin, ok := parseHHMMMinutes(prefs.MorningWakeupTime); ok && isScheduledMinuteWindow(nowMin, targetMin, 15) {
			if s.tryRecordNotificationDelivery(ctx, userID, "morning_wakeup", localDate) {
				_, _ = s.sendPushToUser(
					ctx,
					userID,
					"☀️ Good Morning, Hunter",
					"A fresh day awaits—your daily quests, steps, and habits are ready whenever you are.",
					map[string]string{"type": "morning_wakeup", "route": "home"},
				)
			}
		}
	}

	// 2. Scheduled Workout Session Reminder (only on configured training weekdays & if not logged today)
	workoutDayActive := len(trainingWeekdays) == 0 || containsInt(trainingWeekdays, isoWeekday)
	if prefs.WorkoutReminderEnabled && workoutDayActive {
		if targetMin, ok := parseHHMMMinutes(prefs.WorkoutReminderTime); ok && isScheduledMinuteWindow(nowMin, targetMin, 15) {
			var loggedCount int
			_ = s.pool.QueryRow(ctx,
				`SELECT COUNT(*) FROM workout_sessions WHERE user_id = $1 AND session_date = $2`,
				userID, localDate,
			).Scan(&loggedCount)
			if loggedCount == 0 && s.tryRecordNotificationDelivery(ctx, userID, "workout_session", localDate) {
				_, _ = s.sendPushToUser(
					ctx,
					userID,
					"💪 Time to Train, Hunter",
					"Today's workout split is ready. Show up, log your sets, and earn Strength EXP.",
					map[string]string{"type": "workout_session", "route": "workout"},
				)
			}
		}
	}

	// 3. Evening Habit Sweep
	if prefs.HabitReminderEnabled {
		if targetMin, ok := parseHHMMMinutes(prefs.HabitReminderTime); ok && isScheduledMinuteWindow(nowMin, targetMin, 15) {
			remaining := s.countRemainingHabitsForDate(ctx, userID, localDate, nowLocal.Weekday())
			if remaining > 0 && s.tryRecordNotificationDelivery(ctx, userID, "habit_sweep", localDate) {
				_, _ = s.sendPushToUser(
					ctx,
					userID,
					"✨ Evening Check-In",
					fmt.Sprintf("Almost there—%d daily habit(s) still open to wrap up today strong.", remaining),
					map[string]string{"type": "habit_sweep", "route": "habits"},
				)
			}
		}
	}

	// 4. Streak-at-Risk Alert
	if prefs.StreakAlertEnabled {
		if targetMin, ok := parseHHMMMinutes(prefs.StreakAlertTime); ok && isScheduledMinuteWindow(nowMin, targetMin, 15) {
			streak, err := computeStreak(ctx, s.pool, userID, false)
			if err == nil && streak.CurrentStreak > 0 {
				var completedJSON []byte
				_ = s.pool.QueryRow(ctx,
					`SELECT completed_habits FROM daily_progress WHERE user_id = $1 AND date = $2`,
					userID, localDate,
				).Scan(&completedJSON)
				var completedIDs []string
				if len(completedJSON) > 0 {
					_ = json.Unmarshal(completedJSON, &completedIDs)
				}
				if len(completedIDs) == 0 && s.tryRecordNotificationDelivery(ctx, userID, "streak_risk", localDate) {
					_, _ = s.sendPushToUser(
						ctx,
						userID,
						"🔥 Keep Your Streak Alive",
						fmt.Sprintf("One quick check-in before midnight protects your %d-day streak—you've got this!", streak.CurrentStreak),
						map[string]string{"type": "streak_risk", "route": "home"},
					)
				}
			}
		}
	}
}

func (s *Server) countRemainingHabitsForDate(ctx context.Context, userID, localDate string, weekday time.Weekday) int {
	rows, err := s.pool.Query(ctx,
		`SELECT id, schedule FROM habits WHERE user_id = $1 AND archived_at IS NULL`, userID)
	if err != nil {
		return 0
	}
	var scheduledIDs []string
	for rows.Next() {
		var id string
		var schedule int16
		if scanErr := rows.Scan(&id, &schedule); scanErr == nil {
			if isHabitScheduledForWeekday(schedule, weekday) {
				scheduledIDs = append(scheduledIDs, id)
			}
		}
	}
	rows.Close()
	if len(scheduledIDs) == 0 {
		return 0
	}

	var completedJSON []byte
	_ = s.pool.QueryRow(ctx,
		`SELECT completed_habits FROM daily_progress WHERE user_id = $1 AND date = $2`,
		userID, localDate,
	).Scan(&completedJSON)
	completedSet := make(map[string]bool)
	var completedIDs []string
	if len(completedJSON) > 0 && json.Unmarshal(completedJSON, &completedIDs) == nil {
		for _, id := range completedIDs {
			completedSet[id] = true
		}
	}

	remaining := 0
	for _, id := range scheduledIDs {
		if !completedSet[id] {
			remaining++
		}
	}
	return remaining
}

func containsInt(list []int, target int) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
