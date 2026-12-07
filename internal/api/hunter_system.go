package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

type HunterStats struct {
	STR           int `json:"str"`
	AGI           int `json:"agi"`
	VIT           int `json:"vit"`
	END           int `json:"end"`
	StreakShields int `json:"streak_shields"`
}

type QuestItem struct {
	ID           string `json:"id"`
	QuestID      string `json:"quest_id"`
	Description  string `json:"description"`
	TargetCount  int    `json:"target_count"`
	CurrentCount int    `json:"current_count"`
	Unit         string `json:"unit"`
	StatType     string `json:"stat_type"`
	IsCompleted  bool   `json:"is_completed"`
}

type QuestResponse struct {
	ID            string      `json:"id"`
	UserID        string      `json:"user_id"`
	QuestDate     string      `json:"quest_date"`
	Rank          string      `json:"rank"`
	Status        string      `json:"status"`
	Title         string      `json:"title"`
	Description   string      `json:"description"`
	RewardXP      int         `json:"reward_xp"`
	Kind          string      `json:"kind,omitempty"`
	SplitDayID    *string     `json:"split_day_id,omitempty"`
	LinkedDayName *string     `json:"linked_day_name,omitempty"`
	StartedAt     *time.Time  `json:"started_at,omitempty"`
	CompletedAt   *time.Time  `json:"completed_at,omitempty"`
	FailureReason *string     `json:"failure_reason,omitempty"`
	Items         []QuestItem `json:"items"`
}

type UserTitleResponse struct {
	ID         string `json:"id"`
	TitleName  string `json:"title_name"`
	UnlockedAt string `json:"unlocked_at"`
	IsActive   bool   `json:"is_active"`
}

type XPEventResponse struct {
	ID        string  `json:"id"`
	Amount    int     `json:"amount"`
	Source    string  `json:"source"`
	SourceID  *string `json:"source_id,omitempty"`
	CreatedAt string  `json:"created_at"`
}

type HunterProfileResponse struct {
	UserID         string              `json:"user_id"`
	Name           string              `json:"name"`
	Rank           string              `json:"rank"`
	Level          int                 `json:"level"`
	XP             int                 `json:"xp"`
	XPIntoLevel    int                 `json:"xp_into_level"`
	XPForNextLevel int                 `json:"xp_for_next_level"`
	Stats          HunterStats         `json:"stats"`
	ActiveTitle    *string             `json:"active_title,omitempty"`
	Titles         []UserTitleResponse `json:"titles"`
	RecentXPEvents []XPEventResponse   `json:"recent_xp_events"`
	TodayQuest     *QuestResponse      `json:"today_quest,omitempty"`
}

func hunterRankFromLevel(level int) string {
	return tierForLevel(level).Rank
}

func ensureUserStats(ctx context.Context, db dbExecutor, userID string) (HunterStats, error) {
	var hs HunterStats
	err := db.QueryRow(ctx,
		`SELECT str_stat, agi_stat, vit_stat, end_stat, streak_shields FROM user_stats WHERE user_id = $1`, userID).
		Scan(&hs.STR, &hs.AGI, &hs.VIT, &hs.END, &hs.StreakShields)
	if err == nil {
		return hs, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return hs, err
	}

	// Insert defaults
	hs = HunterStats{STR: 10, AGI: 10, VIT: 10, END: 10, StreakShields: 1}
	_, err = db.Exec(ctx,
		`INSERT INTO user_stats (user_id, str_stat, agi_stat, vit_stat, end_stat, streak_shields) VALUES ($1,$2,$3,$4,$5,$6)
		 ON DUPLICATE KEY UPDATE updated_at = now()`,
		userID, hs.STR, hs.AGI, hs.VIT, hs.END, hs.StreakShields)
	return hs, err
}

func loadQuestDetail(ctx context.Context, db dbExecutor, questID string) (QuestResponse, error) {
	var qr QuestResponse
	var questDate time.Time
	var startedAt, completedAt *time.Time
	var failureReason *string
	var kind sql.NullString
	var splitDayID, linkedDayName *string

	err := db.QueryRow(ctx,
		`SELECT q.id, q.user_id, q.quest_date, q.`+"`rank`"+`, q.status, q.title, q.description, q.reward_xp,
		        q.kind, q.split_day_id, wsd.name, q.started_at, q.completed_at, q.failure_reason
		 FROM quests q
		 LEFT JOIN workout_split_days wsd ON wsd.id = q.split_day_id
		 WHERE q.id = $1`, questID).
		Scan(&qr.ID, &qr.UserID, &questDate, &qr.Rank, &qr.Status, &qr.Title, &qr.Description, &qr.RewardXP,
			&kind, &splitDayID, &linkedDayName, &startedAt, &completedAt, &failureReason)
	if err != nil {
		return qr, err
	}
	if kind.Valid {
		qr.Kind = kind.String
	}
	qr.SplitDayID = splitDayID
	qr.LinkedDayName = linkedDayName
	qr.QuestDate = questDate.Format("2006-01-02")
	qr.StartedAt = startedAt
	qr.CompletedAt = completedAt
	qr.FailureReason = failureReason
	qr.Items = []QuestItem{}

	rows, err := db.Query(ctx,
		`SELECT id, quest_id, description, target_count, current_count, unit, stat_type
		 FROM quest_items WHERE quest_id = $1 ORDER BY id`, questID)
	if err != nil {
		return qr, err
	}
	defer rows.Close()

	for rows.Next() {
		var qi QuestItem
		if err := rows.Scan(&qi.ID, &qi.QuestID, &qi.Description, &qi.TargetCount, &qi.CurrentCount, &qi.Unit, &qi.StatType); err != nil {
			return qr, err
		}
		qi.IsCompleted = qi.CurrentCount >= qi.TargetCount
		qr.Items = append(qr.Items, qi)
	}
	return qr, rows.Err()
}

func parseUserLocation(tz string) *time.Location {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

func questDateTimeInLocation(now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

func questDateStringInLocation(now time.Time, tz string) string {
	loc := parseUserLocation(tz)
	return now.In(loc).Format("2006-01-02")
}

func loadUserLocation(ctx context.Context, db dbExecutor, userID string) *time.Location {
	if db == nil || userID == "" {
		return time.UTC
	}
	var tz string
	if err := db.QueryRow(ctx, `SELECT timezone FROM users WHERE id = $1`, userID).Scan(&tz); err != nil {
		return time.UTC
	}
	return parseUserLocation(tz)
}

// evaluateQuestCompletionXP computes the server-authoritative XP reward and
// anti-cheat suspicious flag for a quest completion.
func evaluateQuestCompletionXP(baseRewardXP, setsCount, elapsedSeconds, dailyXPEarnedSoFar int) (xpAwarded int, suspicious bool) {
	if setsCount < MinQuestSets || elapsedSeconds < setsCount*MinSecondsPerSet {
		suspicious = true
		xpAwarded = int(math.Round(float64(baseRewardXP) * SuspiciousXPRatio))
	} else {
		xpAwarded = baseRewardXP
	}
	remainingCap := DailyQuestXPCap - dailyXPEarnedSoFar
	if remainingCap <= 0 {
		return 0, suspicious
	}
	if xpAwarded > remainingCap {
		xpAwarded = remainingCap
	}
	return xpAwarded, suspicious
}

func resolveLazyQuestFailures(ctx context.Context, tx *Tx, userID, todayStr string) error {
	rows, err := tx.Query(ctx,
		`SELECT id FROM quests WHERE user_id = $1 AND quest_date < $2 AND status IN ('pending', 'in_progress')`,
		userID, todayStr)
	if err != nil {
		return err
	}
	defer rows.Close()

	var pastQuestIDs []string
	for rows.Next() {
		var qid string
		if err := rows.Scan(&qid); err == nil {
			pastQuestIDs = append(pastQuestIDs, qid)
		}
	}
	rows.Close()

	if len(pastQuestIDs) == 0 {
		return nil
	}

	stats, err := ensureUserStats(ctx, tx, userID)
	if err != nil {
		return err
	}

	shields := stats.StreakShields
	for _, qid := range pastQuestIDs {
		if shields > 0 {
			shields--
			_, _ = tx.Exec(ctx, `UPDATE user_stats SET streak_shields = $1 WHERE user_id = $2`, shields, userID)
			_, _ = tx.Exec(ctx, `UPDATE quests SET status = 'failed', failure_reason = 'Shield consumed to protect streak' WHERE id = $1`, qid)
		} else {
			_, _ = tx.Exec(ctx, `UPDATE quests SET status = 'failed', failure_reason = 'Quest incomplete - streak penalty' WHERE id = $1`, qid)
		}
	}
	return nil
}

func syncQuestItemsFromWorkouts(ctx context.Context, tx *Tx, userID, questID, questDate string) error {
	var sessionsWithTickedSets int
	var tickedSetsTotal int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(DISTINCT ws.id), COUNT(wss.id)
		 FROM workout_sessions ws
		 JOIN workout_session_sets wss ON wss.session_id = ws.id
		 WHERE ws.user_id = $1 AND ws.session_date = $2 AND wss.is_ticked = 1`,
		userID, questDate).Scan(&sessionsWithTickedSets, &tickedSetsTotal)
	if err != nil {
		return err
	}

	rows, err := tx.Query(ctx,
		`SELECT id, target_count, unit FROM quest_items WHERE quest_id = $1`, questID)
	if err != nil {
		return err
	}
	type itemRow struct {
		id     string
		target int
		unit   string
	}
	var items []itemRow
	for rows.Next() {
		var r itemRow
		if err := rows.Scan(&r.id, &r.target, &r.unit); err != nil {
			rows.Close()
			return err
		}
		items = append(items, r)
	}
	rows.Close()

	for _, itm := range items {
		derived := tickedSetsTotal
		if strings.EqualFold(itm.unit, "session") {
			if sessionsWithTickedSets > 0 {
				derived = 1
			} else {
				derived = 0
			}
		}
		if derived > itm.target {
			derived = itm.target
		}
		if _, err := tx.Exec(ctx,
			`UPDATE quest_items SET current_count = $1 WHERE id = $2`,
			derived, itm.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) handleGetTodayQuest(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var response QuestResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		loc := loadUserLocation(r.Context(), tx, userID)
		todayStr := questDateStringInLocation(time.Now(), loc.String())

		if err := resolveLazyQuestFailures(r.Context(), tx, userID, todayStr); err != nil {
			return err
		}

		// Ensure stats record exists
		_, _ = ensureUserStats(r.Context(), tx, userID)

		// Check if quest exists for today
		var existingID string
		err := tx.QueryRow(r.Context(),
			`SELECT id FROM quests WHERE user_id = $1 AND quest_date = $2`, userID, todayStr).Scan(&existingID)
		if err == nil {
			_ = syncQuestItemsFromWorkouts(r.Context(), tx, userID, existingID, todayStr)
			qr, err := loadQuestDetail(r.Context(), tx, existingID)
			if err != nil {
				return err
			}
			response = qr
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		// Look up user level
		var xp int
		_ = tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&xp)
		level, _, _ := levelFromXP(xp)
		rank := hunterRankFromLevel(level)

		questID := uuid.New().String()
		kind := "program"
		var splitDayID *string
		title := "Daily Awakening Trial"
		desc := "Complete today's training session and log your working sets before midnight."
		rewardXP := 100 + (level * 10)
		if rewardXP > DailyQuestXPCap {
			rewardXP = DailyQuestXPCap
		}

		type questItemSeed struct {
			desc         string
			target       int
			unit         string
			stat         string
			exerciseName *string
			exerciseID   *string
		}
		items := []questItemSeed{
			{desc: "Complete Scheduled Training Session", target: 1, unit: "session", stat: "STR"},
			{desc: "Log Working Sets", target: MinQuestSets, unit: "sets", stat: "VIT"},
		}

		// Link today's quest to today's active generated plan day if one exists
		goWd := int(time.Now().In(loc).Weekday())
		if goWd == 0 {
			goWd = 7
		}
		var dayID, dayName string
		var isRest bool
		dayErr := tx.QueryRow(r.Context(),
			`SELECT wsd.id, wsd.name, wsd.is_rest
			 FROM workout_split_days wsd
			 JOIN workout_splits ws ON ws.id = wsd.split_id
			 WHERE ws.user_id = $1 AND ws.is_active = true AND ws.is_generated = true AND wsd.weekday = $2
			 LIMIT 1`, userID, goWd).Scan(&dayID, &dayName, &isRest)
		if dayErr == nil {
			splitDayID = &dayID
			title = dayName
			if isRest {
				desc = "Rest day: optional 10-minute mobility trial for bonus XP."
				rewardXP = 40
				mobName := "Guided Mobility Flow"
				mobID := "ex-mobility-flow"
				items = []questItemSeed{
					{desc: "10-Minute Mobility Flow", target: 1, unit: "sets", stat: "VIT", exerciseName: &mobName, exerciseID: &mobID},
				}
			} else {
				exRows, err := tx.Query(r.Context(),
					`SELECT exercise_name, target_sets, exercise_id
					 FROM workout_split_exercises
					 WHERE split_day_id = $1 ORDER BY exercise_order`, dayID)
				if err == nil {
					var planItems []questItemSeed
					for exRows.Next() {
						var exName string
						var tSets int
						var exID *string
						if err := exRows.Scan(&exName, &tSets, &exID); err == nil {
							nameCopy := exName
							planItems = append(planItems, questItemSeed{
								desc:         exName,
								target:       tSets,
								unit:         "sets",
								stat:         "STR",
								exerciseName: &nameCopy,
								exerciseID:   exID,
							})
						}
					}
					exRows.Close()
					if len(planItems) > 0 {
						items = planItems
					}
				}
			}
		}

		if _, err := tx.Exec(r.Context(),
			"INSERT INTO quests (id, user_id, quest_date, `rank`, status, title, description, reward_xp, kind, split_day_id) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8,$9)",
			questID, userID, todayStr, rank, title, desc, rewardXP, kind, splitDayID); err != nil {
			return fmt.Errorf("create quest: %w", err)
		}

		for _, itm := range items {
			itemID := uuid.New().String()
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO quest_items (id, quest_id, description, target_count, current_count, unit, stat_type, exercise_name, exercise_id)
				 VALUES ($1,$2,$3,$4,0,$5,$6,$7,$8)`,
				itemID, questID, itm.desc, itm.target, itm.unit, itm.stat, itm.exerciseName, itm.exerciseID); err != nil {
				return fmt.Errorf("create quest item: %w", err)
			}
		}

		qr, err := loadQuestDetail(r.Context(), tx, questID)
		if err != nil {
			return err
		}
		response = qr
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get today quest: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleStartQuest(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	questID := r.PathValue("id")

	var response QuestResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		var owner string
		var status string
		err := tx.QueryRow(r.Context(),
			`SELECT user_id, status FROM quests WHERE id = $1`, questID).Scan(&owner, &status)
		if errors.Is(err, sql.ErrNoRows) {
			return errNotFound
		}
		if err != nil {
			return err
		}
		if owner != userID {
			return errNotFound
		}

		if status == "pending" {
			if _, err := tx.Exec(r.Context(),
				`UPDATE quests SET status = 'in_progress', started_at = now() WHERE id = $1`, questID); err != nil {
				return err
			}
		}

		qr, err := loadQuestDetail(r.Context(), tx, questID)
		if err != nil {
			return err
		}
		response = qr
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "quest not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start quest: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleUpdateQuestProgress(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	questID := r.PathValue("id")

	var response QuestResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		var owner string
		var status string
		var questDate time.Time
		err := tx.QueryRow(r.Context(),
			`SELECT user_id, status, quest_date FROM quests WHERE id = $1`, questID).Scan(&owner, &status, &questDate)
		if errors.Is(err, sql.ErrNoRows) {
			return errNotFound
		}
		if err != nil {
			return err
		}
		if owner != userID {
			return errNotFound
		}

		if status == "pending" {
			_, _ = tx.Exec(r.Context(), `UPDATE quests SET status = 'in_progress', started_at = now() WHERE id = $1`, questID)
		}

		// Server-derived progress from logged ticked workout sets only (never client-controlled).
		if err := syncQuestItemsFromWorkouts(r.Context(), tx, userID, questID, questDate.Format("2006-01-02")); err != nil {
			return err
		}

		qr, err := loadQuestDetail(r.Context(), tx, questID)
		if err != nil {
			return err
		}
		response = qr
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "quest not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update progress: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleCompleteQuest(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	questID := r.PathValue("id")

	var req struct {
		SessionID       *string `json:"session_id"`
		ClientRequestID *string `json:"client_request_id"`
	}
	if r.Body != nil {
		_ = decodeJSON(r, &req)
	}

	var resp struct {
		Quest          QuestResponse `json:"quest"`
		XPEarned       int           `json:"xp_earned"`
		Suspicious     bool          `json:"suspicious"`
		Stats          HunterStats   `json:"stats"`
		UnlockedTitles []string      `json:"unlocked_titles"`
		OldLevel       int           `json:"old_level"`
		NewLevel       int           `json:"new_level"`
		OldRank        string        `json:"old_rank"`
		NewRank        string        `json:"new_rank"`
	}

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		qr, err := loadQuestDetail(r.Context(), tx, questID)
		if errors.Is(err, sql.ErrNoRows) {
			return errNotFound
		}
		if err != nil {
			return err
		}
		if qr.UserID != userID {
			return errNotFound
		}

		// Idempotency check by status or client_request_id
		var existingReqID *string
		var existingSuspicious bool
		_ = tx.QueryRow(r.Context(),
			`SELECT client_request_id, suspicious FROM quests WHERE id = $1`, questID).
			Scan(&existingReqID, &existingSuspicious)

		if qr.Status == "completed" ||
			(req.ClientRequestID != nil && *req.ClientRequestID != "" && existingReqID != nil && *existingReqID == *req.ClientRequestID) {
			stats, _ := ensureUserStats(r.Context(), tx, userID)
			resp.Quest = qr
			resp.XPEarned = 0
			resp.Suspicious = existingSuspicious
			resp.Stats = stats
			resp.UnlockedTitles = []string{}
			return nil
		}

		// Require a linked workout session on the quest date
		var linkedSessionID string
		var sessionCreatedAt time.Time
		if req.SessionID != nil && strings.TrimSpace(*req.SessionID) != "" {
			err = tx.QueryRow(r.Context(),
				`SELECT id, created_at FROM workout_sessions WHERE id = $1 AND user_id = $2`,
				strings.TrimSpace(*req.SessionID), userID).Scan(&linkedSessionID, &sessionCreatedAt)
		} else {
			err = tx.QueryRow(r.Context(),
				`SELECT id, created_at FROM workout_sessions WHERE user_id = $1 AND session_date = $2 ORDER BY created_at DESC LIMIT 1`,
				userID, qr.QuestDate).Scan(&linkedSessionID, &sessionCreatedAt)
		}
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("a logged workout session is required to complete this quest")
		}
		if err != nil {
			return err
		}

		// Sync item progress from server-side logged ticked sets
		if err := syncQuestItemsFromWorkouts(r.Context(), tx, userID, questID, qr.QuestDate); err != nil {
			return err
		}

		// Count ticked sets in the linked session
		var setsCount int
		if err := tx.QueryRow(r.Context(),
			`SELECT COUNT(*) FROM workout_session_sets WHERE session_id = $1 AND user_id = $2 AND is_ticked = 1`,
			linkedSessionID, userID).Scan(&setsCount); err != nil {
			return err
		}
		if setsCount == 0 {
			return errors.New("at least one ticked workout set is required to complete this quest")
		}

		// Compute elapsed seconds since quest start (or session start)
		refStart := sessionCreatedAt
		if qr.StartedAt != nil && qr.StartedAt.Before(refStart) {
			refStart = *qr.StartedAt
		}
		elapsedSeconds := int(time.Since(refStart).Seconds())
		if elapsedSeconds < 0 {
			elapsedSeconds = 0
		}

		// Compute daily quest XP already earned today (user's local date)
		var dailyXPEarned int
		_ = tx.QueryRow(r.Context(),
			`SELECT COALESCE(SUM(xe.amount), 0)
			 FROM xp_events xe
			 JOIN quests q ON q.id = xe.source_id
			 WHERE xe.user_id = $1 AND xe.source = 'quest' AND q.quest_date = $2`,
			userID, qr.QuestDate).Scan(&dailyXPEarned)

		xpAwarded, suspicious := evaluateQuestCompletionXP(qr.RewardXP, setsCount, elapsedSeconds, dailyXPEarned)

		// Mark completed with session link, suspicious flag, and client_request_id
		var clientReqIDParam *string
		if req.ClientRequestID != nil && strings.TrimSpace(*req.ClientRequestID) != "" {
			v := strings.TrimSpace(*req.ClientRequestID)
			clientReqIDParam = &v
		}
		if _, err := tx.Exec(r.Context(),
			`UPDATE quests SET status = 'completed', completed_at = now(), session_id = $2, suspicious = $3, client_request_id = COALESCE($4, client_request_id) WHERE id = $1`,
			questID, linkedSessionID, suspicious, clientReqIDParam); err != nil {
			return err
		}

		var preXP int
		_ = tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&preXP)
		oldLevel, _, _ := levelFromXP(preXP)
		oldRank := hunterRankFromLevel(oldLevel)

		// Award XP
		if xpAwarded > 0 {
			eventID := uuid.New().String()
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO xp_events (id, user_id, amount, source, source_id) VALUES ($1,$2,$3,'quest',$4)`,
				eventID, userID, xpAwarded, questID); err != nil {
				return err
			}
			_, _ = tx.Exec(r.Context(), `UPDATE users SET xp = xp + $1 WHERE id = $2`, xpAwarded, userID)
		}

		// Increment Stats
		stats, err := ensureUserStats(r.Context(), tx, userID)
		if err != nil {
			return err
		}

		var addSTR, addAGI, addVIT, addEND int
		for _, itm := range qr.Items {
			switch strings.ToUpper(itm.StatType) {
			case "STR":
				addSTR++
			case "AGI":
				addAGI++
			case "VIT":
				addVIT++
			case "END":
				addEND++
			}
		}
		stats.STR += addSTR
		stats.AGI += addAGI
		stats.VIT += addVIT
		stats.END += addEND

		_, _ = tx.Exec(r.Context(),
			`UPDATE user_stats SET str_stat = $1, agi_stat = $2, vit_stat = $3, end_stat = $4 WHERE user_id = $5`,
			stats.STR, stats.AGI, stats.VIT, stats.END, userID)

		// Check Title Unlocks (IP-clean)
		var unlocked []string
		unlockTitle := func(titleName string) {
			var exists bool
			_ = tx.QueryRow(r.Context(),
				`SELECT EXISTS(SELECT 1 FROM user_titles WHERE user_id = $1 AND title_name = $2)`,
				userID, titleName).Scan(&exists)
			if !exists {
				tid := uuid.New().String()
				_, _ = tx.Exec(r.Context(),
					`INSERT INTO user_titles (id, user_id, title_name, is_active) VALUES ($1,$2,$3,false)`,
					tid, userID, titleName)
				unlocked = append(unlocked, titleName)
			}
		}

		unlockTitle("Awakened")

		var currentXP int
		_ = tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&currentXP)
		level, _, _ := levelFromXP(currentXP)

		if level >= 10 {
			unlockTitle("D-Rank Initiate")
		}
		if level >= 20 {
			unlockTitle("C-Rank Vanguard")
		}
		if level >= 50 {
			unlockTitle("S-Rank Hunter")
		}
		if level >= 70 {
			unlockTitle("National Level Hunter")
		}
		if level >= 90 {
			unlockTitle("Shadow Monarch")
		}

		updatedQuest, err := loadQuestDetail(r.Context(), tx, questID)
		if err != nil {
			return err
		}

		resp.Quest = updatedQuest
		resp.XPEarned = xpAwarded
		resp.Suspicious = suspicious
		resp.Stats = stats
		resp.UnlockedTitles = unlocked
		resp.OldLevel = oldLevel
		resp.NewLevel = level
		resp.OldRank = oldRank
		resp.NewRank = hunterRankFromLevel(level)
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "quest not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetHunterSystemProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var name string
	var xp int
	err := s.pool.QueryRow(r.Context(),
		`SELECT display_name, xp FROM users WHERE id = $1`, userID).Scan(&name, &xp)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}

	level, xpIntoLevel, xpForNext := levelFromXP(xp)
	rank := hunterRankFromLevel(level)

	stats, err := ensureUserStats(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load hunter stats")
		return
	}

	// Titles
	titleRows, err := s.pool.Query(r.Context(),
		`SELECT id, title_name, unlocked_at, is_active FROM user_titles WHERE user_id = $1 ORDER BY unlocked_at DESC`, userID)
	titles := []UserTitleResponse{}
	var activeTitle *string
	if err == nil {
		for titleRows.Next() {
			var ut UserTitleResponse
			var unl time.Time
			if err := titleRows.Scan(&ut.ID, &ut.TitleName, &unl, &ut.IsActive); err == nil {
				ut.UnlockedAt = unl.Format("2006-01-02")
				titles = append(titles, ut)
				if ut.IsActive {
					activeTitle = &ut.TitleName
				}
			}
		}
		titleRows.Close()
	}

	// Recent XP events
	eventRows, err := s.pool.Query(r.Context(),
		`SELECT id, amount, source, source_id, created_at FROM xp_events WHERE user_id = $1 ORDER BY created_at DESC LIMIT 10`, userID)
	events := []XPEventResponse{}
	if err == nil {
		for eventRows.Next() {
			var ev XPEventResponse
			var cr time.Time
			if err := eventRows.Scan(&ev.ID, &ev.Amount, &ev.Source, &ev.SourceID, &cr); err == nil {
				ev.CreatedAt = cr.Format("2006-01-02 15:04:05")
				events = append(events, ev)
			}
		}
		eventRows.Close()
	}

	// Today's quest if any (computed in user's IANA timezone)
	loc := loadUserLocation(r.Context(), s.pool, userID)
	todayStr := questDateStringInLocation(time.Now(), loc.String())
	var todayQuest *QuestResponse
	var todayQID string
	err = s.pool.QueryRow(r.Context(),
		`SELECT id FROM quests WHERE user_id = $1 AND quest_date = $2`, userID, todayStr).Scan(&todayQID)
	if err == nil {
		if qDetail, err := loadQuestDetail(r.Context(), s.pool, todayQID); err == nil {
			todayQuest = &qDetail
		}
	}

	profile := HunterProfileResponse{
		UserID:         userID,
		Name:           name,
		Rank:           rank,
		Level:          level,
		XP:             xp,
		XPIntoLevel:    xpIntoLevel,
		XPForNextLevel: xpForNext,
		Stats:          stats,
		ActiveTitle:    activeTitle,
		Titles:         titles,
		RecentXPEvents: events,
		TodayQuest:     todayQuest,
	}

	writeJSON(w, http.StatusOK, profile)
}
