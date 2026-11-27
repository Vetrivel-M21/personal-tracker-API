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
	switch {
	case level >= 50:
		return "S"
	case level >= 40:
		return "A"
	case level >= 30:
		return "B"
	case level >= 20:
		return "C"
	case level >= 10:
		return "D"
	default:
		return "E"
	}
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

	err := db.QueryRow(ctx,
		"SELECT id, user_id, quest_date, `rank`, status, title, description, reward_xp, started_at, completed_at, failure_reason FROM quests WHERE id = $1", questID).
		Scan(&qr.ID, &qr.UserID, &questDate, &qr.Rank, &qr.Status, &qr.Title, &qr.Description, &qr.RewardXP, &startedAt, &completedAt, &failureReason)
	if err != nil {
		return qr, err
	}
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

func resolveLazyQuestFailures(ctx context.Context, tx *Tx, userID string) error {
	todayStr := time.Now().UTC().Format("2006-01-02")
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

func (s *Server) handleGetTodayQuest(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	todayStr := time.Now().UTC().Format("2006-01-02")

	var response QuestResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		if err := resolveLazyQuestFailures(r.Context(), tx, userID); err != nil {
			return err
		}

		// Ensure stats record exists
		_, _ = ensureUserStats(r.Context(), tx, userID)

		// Check if quest exists for today
		var existingID string
		err := tx.QueryRow(r.Context(),
			`SELECT id FROM quests WHERE user_id = $1 AND quest_date = $2`, userID, todayStr).Scan(&existingID)
		if err == nil {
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
		title := "Daily Awakening Training"
		desc := "Mandatory physical trials to reinforce your body for higher rank gates. Complete all trials before midnight."
		rewardXP := 100 + (level * 10)

		items := []struct {
			desc   string
			target int
			unit   string
			stat   string
		}{
			{"Perform 50 Push-Ups", 50, "reps", "STR"},
			{"Complete 1 Workout Session", 1, "session", "VIT"},
			{"Hydrate & Log Daily Discipline", 1, "check", "END"},
		}

		if rank == "C" || rank == "B" {
			title = "Advanced Hunter Trial"
			desc = "High-tier conditioning trials required for mid-rank hunters."
			items = []struct {
				desc   string
				target int
				unit   string
				stat   string
			}{
				{"Perform 80 Push-Ups / Pull-Ups", 80, "reps", "STR"},
				{"Complete Core & Midline Stability", 60, "reps", "AGI"},
				{"Complete 1 Hard Workout Session", 1, "session", "VIT"},
			}
		} else if rank == "A" || rank == "S" {
			title = "Monarch Realm Crucible"
			desc = "Supreme trials designed to push physical limits past human boundaries."
			items = []struct {
				desc   string
				target int
				unit   string
				stat   string
			}{
				{"Perform 120 Calisthenics Reps", 120, "reps", "STR"},
				{"High-Intensity Conditioning", 1, "session", "AGI"},
				{"Master Level Workout", 1, "session", "VIT"},
			}
		}

		if _, err := tx.Exec(r.Context(),
			"INSERT INTO quests (id, user_id, quest_date, `rank`, status, title, description, reward_xp) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7)",
			questID, userID, todayStr, rank, title, desc, rewardXP); err != nil {
			return fmt.Errorf("create quest: %w", err)
		}

		for _, itm := range items {
			itemID := uuid.New().String()
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO quest_items (id, quest_id, description, target_count, current_count, unit, stat_type)
				 VALUES ($1,$2,$3,$4,0,$5,$6)`,
				itemID, questID, itm.desc, itm.target, itm.unit, itm.stat); err != nil {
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

	var req struct {
		ItemID *string `json:"itemId"`
		Count  *int    `json:"count"`
		Delta  *int    `json:"delta"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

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
			_, _ = tx.Exec(r.Context(), `UPDATE quests SET status = 'in_progress', started_at = now() WHERE id = $1`, questID)
		}

		if req.ItemID != nil && *req.ItemID != "" {
			if req.Count != nil {
				_, _ = tx.Exec(r.Context(),
					`UPDATE quest_items SET current_count = $1 WHERE id = $2 AND quest_id = $3`,
					*req.Count, *req.ItemID, questID)
			} else if req.Delta != nil {
				_, _ = tx.Exec(r.Context(),
					`UPDATE quest_items SET current_count = current_count + $1 WHERE id = $2 AND quest_id = $3`,
					*req.Delta, *req.ItemID, questID)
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
		writeError(w, http.StatusInternalServerError, "failed to update progress: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleCompleteQuest(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	questID := r.PathValue("id")

	var resp struct {
		Quest          QuestResponse `json:"quest"`
		XPEarned       int           `json:"xp_earned"`
		Stats          HunterStats   `json:"stats"`
		UnlockedTitles []string      `json:"unlocked_titles"`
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

		if qr.Status == "completed" {
			stats, _ := ensureUserStats(r.Context(), tx, userID)
			resp.Quest = qr
			resp.XPEarned = 0
			resp.Stats = stats
			resp.UnlockedTitles = []string{}
			return nil
		}

		// Verify all items are completed
		for _, itm := range qr.Items {
			if itm.CurrentCount < itm.TargetCount {
				return errors.New("all quest items must be completed before claiming rewards")
			}
		}

		// Mark completed
		if _, err := tx.Exec(r.Context(),
			`UPDATE quests SET status = 'completed', completed_at = now() WHERE id = $1`, questID); err != nil {
			return err
		}

		// Award XP
		eventID := uuid.New().String()
		if _, err := tx.Exec(r.Context(),
			`INSERT INTO xp_events (id, user_id, amount, source, source_id) VALUES ($1,$2,$3,'quest',$4)`,
			eventID, userID, qr.RewardXP, questID); err != nil {
			return err
		}
		_, _ = tx.Exec(r.Context(), `UPDATE users SET xp = xp + $1 WHERE id = $2`, qr.RewardXP, userID)

		// Increment Hunter Stats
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

		// Check Title Unlocks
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

		unlockTitle("Awakened Hunter")

		var currentXP int
		_ = tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&currentXP)
		level, _, _ := levelFromXP(currentXP)

		if level >= 10 {
			unlockTitle("E-Rank Striker")
		}
		if level >= 25 {
			unlockTitle("Shadow Soldier")
		}
		if level >= 50 {
			unlockTitle("Monarch of Fitness")
		}

		updatedQuest, err := loadQuestDetail(r.Context(), tx, questID)
		if err != nil {
			return err
		}

		resp.Quest = updatedQuest
		resp.XPEarned = qr.RewardXP
		resp.Stats = stats
		resp.UnlockedTitles = unlocked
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

	// Today's quest if any
	todayStr := time.Now().UTC().Format("2006-01-02")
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
