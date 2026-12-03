package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

const planRegenerateCooldown = 24 * time.Hour

type PlanExerciseSpec struct {
	ID           string
	Name         string
	Slot         string // push, pull, legs, hinge, core, cardio, mobility
	Equipment    string // bodyweight, dumbbell, barbell, cable, machine, other
	Tags         []string
	IsBodyweight bool
	IsTimed      bool
}

type GeneratedPlanExercise struct {
	ExerciseID   string `json:"exercise_id"`
	ExerciseName string `json:"exercise_name"`
	Slot         string `json:"slot"`
	TargetSets   int    `json:"target_sets"`
	TargetReps   string `json:"target_reps"`
	Notes        string `json:"notes,omitempty"`
}

type GeneratedPlanDay struct {
	DayOrder  int                     `json:"day_order"`
	Weekday   int                     `json:"weekday"` // 1=Mon .. 7=Sun
	Name      string                  `json:"name"`
	IsRest    bool                    `json:"is_rest"`
	Exercises []GeneratedPlanExercise `json:"exercises"`
}

type GeneratedPlan struct {
	Name            string             `json:"name"`
	SplitType       string             `json:"split_type"`
	ProfileVersion  string             `json:"profile_version"`
	IsStarterPlan   bool               `json:"is_starter_plan"`
	CautionMessage  string             `json:"caution_message,omitempty"`
	Disclaimer      string             `json:"disclaimer"`
	ProgressionRule string             `json:"progression_rule"`
	DeloadRule      string             `json:"deload_rule"`
	SessionMinutes  int                `json:"session_minutes"`
	Days            []GeneratedPlanDay `json:"days"`
}

var canonicalPlanCatalog = []PlanExerciseSpec{
	// Push
	{ID: "ex-bench-press", Name: "Bench Press", Slot: "push", Equipment: "barbell", Tags: []string{}},
	{ID: "ex-incline-db-press", Name: "Incline Dumbbell Press", Slot: "push", Equipment: "dumbbell", Tags: []string{}},
	{ID: "ex-overhead-press", Name: "Overhead Press", Slot: "push", Equipment: "barbell", Tags: []string{"overhead"}},
	{ID: "ex-seated-db-press", Name: "Seated Dumbbell Shoulder Press", Slot: "push", Equipment: "dumbbell", Tags: []string{"overhead"}},
	{ID: "ex-lateral-raise", Name: "Lateral Raise", Slot: "push", Equipment: "dumbbell", Tags: []string{}},
	{ID: "ex-cable-fly", Name: "Cable Fly", Slot: "push", Equipment: "cable", Tags: []string{}},
	{ID: "ex-flat-db-fly", Name: "Flat Dumbbell Fly", Slot: "push", Equipment: "dumbbell", Tags: []string{}},
	{ID: "ex-triceps-pushdown", Name: "Triceps Pushdown", Slot: "push", Equipment: "cable", Tags: []string{}},
	{ID: "ex-dips", Name: "Dips", Slot: "push", Equipment: "bodyweight", Tags: []string{"overhead"}, IsBodyweight: true},
	{ID: "ex-push-ups", Name: "Push-Ups", Slot: "push", Equipment: "bodyweight", Tags: []string{"wrist_loaded"}, IsBodyweight: true},
	{ID: "ex-diamond-push-ups", Name: "Diamond Push-Ups", Slot: "push", Equipment: "bodyweight", Tags: []string{"wrist_loaded"}, IsBodyweight: true},
	{ID: "ex-pike-push-ups", Name: "Pike Push-Ups", Slot: "push", Equipment: "bodyweight", Tags: []string{"overhead", "wrist_loaded"}, IsBodyweight: true},
	{ID: "ex-wall-push-ups", Name: "Incline Push-Ups", Slot: "push", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},

	// Pull
	{ID: "ex-pull-ups", Name: "Pull-Ups", Slot: "pull", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},
	{ID: "ex-chin-ups", Name: "Chin-Ups", Slot: "pull", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},
	{ID: "ex-inverted-rows", Name: "Inverted Rows", Slot: "pull", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},
	{ID: "ex-lat-pulldown", Name: "Lat Pulldown", Slot: "pull", Equipment: "cable", Tags: []string{}},
	{ID: "ex-seated-cable-row", Name: "Seated Cable Row", Slot: "pull", Equipment: "cable", Tags: []string{}},
	{ID: "ex-dumbbell-row", Name: "Dumbbell Row", Slot: "pull", Equipment: "dumbbell", Tags: []string{}},
	{ID: "ex-barbell-row", Name: "Barbell Row", Slot: "pull", Equipment: "barbell", Tags: []string{"back_loaded"}},
	{ID: "ex-face-pull", Name: "Face Pull", Slot: "pull", Equipment: "cable", Tags: []string{}},
	{ID: "ex-dumbbell-curl", Name: "Dumbbell Curl", Slot: "pull", Equipment: "dumbbell", Tags: []string{}},
	{ID: "ex-front-lever-hold", Name: "Front Lever Hold", Slot: "pull", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true, IsTimed: true},

	// Legs
	{ID: "ex-back-squat", Name: "Back Squat", Slot: "legs", Equipment: "barbell", Tags: []string{"knee_unfriendly"}},
	{ID: "ex-goblet-squat", Name: "Goblet Squat", Slot: "legs", Equipment: "dumbbell", Tags: []string{}},
	{ID: "ex-leg-press", Name: "Leg Press", Slot: "legs", Equipment: "machine", Tags: []string{}},
	{ID: "ex-leg-extension", Name: "Leg Extension", Slot: "legs", Equipment: "machine", Tags: []string{}},
	{ID: "ex-walking-lunges", Name: "Walking Lunges", Slot: "legs", Equipment: "dumbbell", Tags: []string{"knee_unfriendly"}},
	{ID: "ex-bodyweight-squats", Name: "Bodyweight Squats", Slot: "legs", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},
	{ID: "ex-pistol-squats", Name: "Pistol Squats", Slot: "legs", Equipment: "bodyweight", Tags: []string{"knee_unfriendly"}, IsBodyweight: true},
	{ID: "ex-jump-squats", Name: "Jump Squats", Slot: "legs", Equipment: "bodyweight", Tags: []string{"knee_unfriendly", "impact"}, IsBodyweight: true},
	{ID: "ex-standing-calf-raise", Name: "Standing Calf Raise", Slot: "legs", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},

	// Hinge
	{ID: "ex-deadlift", Name: "Deadlift", Slot: "hinge", Equipment: "barbell", Tags: []string{"back_loaded"}},
	{ID: "ex-romanian-deadlift", Name: "Romanian Deadlift", Slot: "hinge", Equipment: "barbell", Tags: []string{"back_loaded"}},
	{ID: "ex-leg-curl", Name: "Leg Curl", Slot: "hinge", Equipment: "machine", Tags: []string{}},
	{ID: "ex-glute-bridge", Name: "Glute Bridge", Slot: "hinge", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},

	// Core / Skills / Cardio
	{ID: "ex-plank", Name: "Plank", Slot: "core", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true, IsTimed: true},
	{ID: "ex-side-plank", Name: "Side Plank", Slot: "core", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true, IsTimed: true},
	{ID: "ex-hollow-hold", Name: "Hollow Hold", Slot: "core", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true, IsTimed: true},
	{ID: "ex-lsit", Name: "L-Sit", Slot: "core", Equipment: "bodyweight", Tags: []string{"wrist_loaded"}, IsBodyweight: true, IsTimed: true},
	{ID: "ex-hanging-knee-raise", Name: "Hanging Knee Raise", Slot: "core", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},
	{ID: "ex-russian-twist", Name: "Russian Twist", Slot: "core", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true},
	{ID: "ex-mountain-climbers", Name: "Mountain Climbers", Slot: "cardio", Equipment: "bodyweight", Tags: []string{"impact"}, IsBodyweight: true},
	{ID: "ex-cycling", Name: "Cycling", Slot: "cardio", Equipment: "machine", Tags: []string{}, IsTimed: true},
	{ID: "ex-rowing", Name: "Rowing", Slot: "cardio", Equipment: "machine", Tags: []string{}, IsTimed: true},
	{ID: "ex-mobility-flow", Name: "Guided Mobility Flow", Slot: "mobility", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true, IsTimed: true},
	{ID: "ex-brisk-walk", Name: "Brisk Walk", Slot: "cardio", Equipment: "bodyweight", Tags: []string{}, IsBodyweight: true, IsTimed: true},
}

func computeProfileVersion(p UserProfileResponse) string {
	raw, _ := json.Marshal(struct {
		Goal       string   `json:"g"`
		Exp        string   `json:"e"`
		Days       []int    `json:"d"`
		Min        int      `json:"m"`
		Equip      string   `json:"q"`
		Limits     []string `json:"l"`
		Health     []string `json:"h"`
		Clearance  bool     `json:"c"`
		Under18    bool     `json:"u"`
	}{
		Goal:      p.PrimaryGoal,
		Exp:       p.Experience,
		Days:      p.TrainingWeekdays,
		Min:       p.SessionMinutes,
		Equip:     p.Equipment,
		Limits:    p.Limitations,
		Health:    p.HealthFlags,
		Clearance: p.ClearanceAck,
		Under18:   p.IsUnder18,
	})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}

func hasRedFlagWithoutClearance(p UserProfileResponse) bool {
	if p.ClearanceAck {
		return false
	}
	for _, f := range p.HealthFlags {
		switch f {
		case "heart_bp", "chest_pain_dizziness", "recent_surgery_injury", "pregnancy_postpartum":
			return true
		}
	}
	return false
}

func equipmentAllowed(userEquip, exEquip string) bool {
	switch userEquip {
	case "gym":
		return true
	case "home_basic":
		return exEquip == "bodyweight" || exEquip == "dumbbell" || exEquip == "other"
	default: // "none"
		return exEquip == "bodyweight"
	}
}

func isExerciseForbidden(ex PlanExerciseSpec, limitations []string) bool {
	tagSet := make(map[string]bool, len(ex.Tags))
	for _, t := range ex.Tags {
		tagSet[t] = true
	}
	for _, lim := range limitations {
		switch lim {
		case "knee":
			if tagSet["knee_unfriendly"] || tagSet["impact"] {
				return true
			}
		case "shoulder":
			if tagSet["overhead"] || tagSet["shoulder_loaded"] {
				return true
			}
		case "lower_back":
			if tagSet["back_loaded"] {
				return true
			}
		case "wrist_elbow":
			if tagSet["wrist_loaded"] {
				return true
			}
		case "ankle_hip":
			if tagSet["impact"] || tagSet["knee_unfriendly"] {
				return true
			}
		}
	}
	return false
}

func filterCatalogForProfile(catalog []PlanExerciseSpec, p UserProfileResponse) []PlanExerciseSpec {
	out := make([]PlanExerciseSpec, 0, len(catalog))
	for _, ex := range catalog {
		if !equipmentAllowed(p.Equipment, ex.Equipment) {
			continue
		}
		if isExerciseForbidden(ex, p.Limitations) {
			continue
		}
		out = append(out, ex)
	}
	return out
}

func pickExerciseForSlot(filtered []PlanExerciseSpec, slot string, variant int, used map[string]bool) *PlanExerciseSpec {
	var candidates []PlanExerciseSpec
	for _, ex := range filtered {
		if ex.Slot == slot {
			candidates = append(candidates, ex)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	for i := 0; i < len(candidates); i++ {
		idx := (variant + i) % len(candidates)
		if !used[candidates[idx].ID] {
			chosen := candidates[idx]
			used[chosen.ID] = true
			return &chosen
		}
	}
	chosen := candidates[variant%len(candidates)]
	return &chosen
}

func setsAndRepsForGoal(goal, experience string, isUnder18, isTimed bool) (sets int, reps string, note string) {
	if isTimed {
		return 3, "30s hold", "Controlled breathing, clean alignment"
	}
	switch goal {
	case "strength":
		sets, reps = 4, "4-6"
	case "fat_loss":
		sets, reps = 3, "12-15"
	case "skills":
		sets, reps = 3, "5-8"
	case "endurance":
		sets, reps = 3, "15-20"
	case "muscle":
		sets, reps = 3, "8-12"
	default:
		sets, reps = 3, "8-12"
	}
	if experience == "none" {
		if sets > 3 {
			sets = 3
		}
		note = "Bodyweight/light load, leave 2 reps in reserve (2-week calibration)"
	}
	if isUnder18 && sets > 3 {
		sets = 3
	}
	return sets, reps, note
}

// GeneratePlan deterministically builds a personalized weekly workout plan from
// the user's profile and exercise catalog using pure functions.
func GeneratePlan(profile UserProfileResponse, catalog []PlanExerciseSpec) GeneratedPlan {
	if len(catalog) == 0 {
		catalog = canonicalPlanCatalog
	}

	effectiveGoal := profile.PrimaryGoal
	if effectiveGoal == "" {
		effectiveGoal = "general"
	}
	if profile.IsUnder18 && effectiveGoal == "fat_loss" {
		effectiveGoal = "general"
	}

	sessionMinutes := profile.SessionMinutes
	if sessionMinutes < 15 {
		sessionMinutes = 30
	}

	weekdays := append([]int(nil), profile.TrainingWeekdays...)
	sort.Ints(weekdays)
	if len(weekdays) < 2 {
		weekdays = []int{1, 3, 5}
	} else if len(weekdays) > 6 {
		weekdays = weekdays[:6]
	}

	trainingSet := make(map[int]bool, len(weekdays))
	for _, d := range weekdays {
		trainingSet[d] = true
	}

	const disclaimer = "Not medical advice. Consult a healthcare professional before starting an exercise program."
	const progression = "Progress +1 rep or +2.5 kg after 2 consecutive completed sessions."
	const deload = "Every 4th week: deload by reducing working sets by 30%."

	if hasRedFlagWithoutClearance(profile) {
		starterDays := make([]GeneratedPlanDay, 0, 7)
		filtered := filterCatalogForProfile(catalog, UserProfileResponse{
			Equipment:   "none",
			Limitations: profile.Limitations,
		})
		for wd := 1; wd <= 7; wd++ {
			if !trainingSet[wd] {
				starterDays = append(starterDays, GeneratedPlanDay{
					DayOrder: wd,
					Weekday:  wd,
					Name:     "Rest & Recovery",
					IsRest:   true,
					Exercises: []GeneratedPlanExercise{},
				})
				continue
			}
			used := map[string]bool{}
			exs := []GeneratedPlanExercise{}
			for _, slot := range []string{"mobility", "cardio", "core"} {
				if picked := pickExerciseForSlot(filtered, slot, wd, used); picked != nil {
					exs = append(exs, GeneratedPlanExercise{
						ExerciseID:   picked.ID,
						ExerciseName: picked.Name,
						Slot:         picked.Slot,
						TargetSets:   2,
						TargetReps:   "30s easy",
						Notes:        "Low-intensity starter pace",
					})
				}
			}
			starterDays = append(starterDays, GeneratedPlanDay{
				DayOrder:  wd,
				Weekday:   wd,
				Name:      "Gentle Starter Protocol",
				IsRest:    false,
				Exercises: exs,
			})
		}
		return GeneratedPlan{
			Name:            "Gentle Starter Plan",
			SplitType:       "starter",
			ProfileVersion:  computeProfileVersion(profile),
			IsStarterPlan:   true,
			CautionMessage:  "Caution advised. Please check with your doctor before hard training. A gentle starter protocol is ready.",
			Disclaimer:      disclaimer,
			ProgressionRule: "Keep intensity light until medical clearance is confirmed.",
			DeloadRule:      deload,
			SessionMinutes:  20,
			Days:            starterDays,
		}
	}

	filtered := filterCatalogForProfile(catalog, profile)
	numTrainDays := len(weekdays)

	var splitType string
	var dayTemplates []struct {
		name  string
		slots []string
	}
	switch {
	case numTrainDays <= 3:
		splitType = "full_body"
		dayTemplates = []struct {
			name  string
			slots []string
		}{
			{"Full Body A", []string{"push", "pull", "legs", "core"}},
			{"Full Body B", []string{"pull", "legs", "hinge", "push", "core"}},
			{"Full Body A", []string{"push", "legs", "pull", "hinge", "core"}},
		}
	case numTrainDays == 4:
		splitType = "upper_lower"
		dayTemplates = []struct {
			name  string
			slots []string
		}{
			{"Upper A", []string{"push", "pull", "push", "pull", "core"}},
			{"Lower A", []string{"legs", "hinge", "legs", "core"}},
			{"Upper B", []string{"pull", "push", "pull", "push", "core"}},
			{"Lower B", []string{"hinge", "legs", "legs", "core"}},
		}
	case numTrainDays == 5:
		splitType = "ppl_upper_lower"
		dayTemplates = []struct {
			name  string
			slots []string
		}{
			{"Push", []string{"push", "push", "push", "core"}},
			{"Pull", []string{"pull", "pull", "pull", "core"}},
			{"Legs", []string{"legs", "hinge", "legs", "core"}},
			{"Upper", []string{"push", "pull", "push", "pull"}},
			{"Lower", []string{"legs", "hinge", "core"}},
		}
	default: // 6 days
		splitType = "ppl"
		dayTemplates = []struct {
			name  string
			slots []string
		}{
			{"Push A", []string{"push", "push", "push", "core"}},
			{"Pull A", []string{"pull", "pull", "pull", "core"}},
			{"Legs A", []string{"legs", "hinge", "legs", "core"}},
			{"Push B", []string{"push", "push", "push", "core"}},
			{"Pull B", []string{"pull", "pull", "pull", "core"}},
			{"Legs B", []string{"hinge", "legs", "legs", "core"}},
		}
	}

	if effectiveGoal == "fat_loss" {
		for i := range dayTemplates {
			dayTemplates[i].slots = append(dayTemplates[i].slots, "cardio")
		}
	}

	// ~7 minutes per exercise including rest
	maxExercises := sessionMinutes / 7
	if maxExercises < 2 {
		maxExercises = 2
	}
	if maxExercises > 6 {
		maxExercises = 6
	}

	days := make([]GeneratedPlanDay, 0, 7)
	trainIdx := 0
	for wd := 1; wd <= 7; wd++ {
		if !trainingSet[wd] {
			days = append(days, GeneratedPlanDay{
				DayOrder:  wd,
				Weekday:   wd,
				Name:      "Rest & Mobility",
				IsRest:    true,
				Exercises: []GeneratedPlanExercise{},
			})
			continue
		}
		tmpl := dayTemplates[trainIdx%len(dayTemplates)]
		trainIdx++
		used := map[string]bool{}
		exs := make([]GeneratedPlanExercise, 0, maxExercises)
		for slotIdx, slot := range tmpl.slots {
			if len(exs) >= maxExercises {
				break
			}
			picked := pickExerciseForSlot(filtered, slot, trainIdx+slotIdx, used)
			if picked == nil {
				continue
			}
			sets, reps, note := setsAndRepsForGoal(effectiveGoal, profile.Experience, profile.IsUnder18, picked.IsTimed)
			exs = append(exs, GeneratedPlanExercise{
				ExerciseID:   picked.ID,
				ExerciseName: picked.Name,
				Slot:         picked.Slot,
				TargetSets:   sets,
				TargetReps:   reps,
				Notes:        note,
			})
		}
		days = append(days, GeneratedPlanDay{
			DayOrder:  wd,
			Weekday:   wd,
			Name:      tmpl.name,
			IsRest:    false,
			Exercises: exs,
		})
	}

	return GeneratedPlan{
		Name:            fmt.Sprintf("Awakening %s Plan", strings.ReplaceAll(strings.Title(splitType), "_", "/")),
		SplitType:       splitType,
		ProfileVersion:  computeProfileVersion(profile),
		IsStarterPlan:   false,
		Disclaimer:      disclaimer,
		ProgressionRule: progression,
		DeloadRule:      deload,
		SessionMinutes:  sessionMinutes,
		Days:            days,
	}
}

func (s *Server) handleGeneratePlan(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	profile, err := loadUserProfile(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}
	plan := GeneratePlan(profile, canonicalPlanCatalog)
	writeJSON(w, http.StatusOK, plan)
}

func persistGeneratedPlan(ctx context.Context, tx *Tx, userID string, plan GeneratedPlan) (string, error) {
	// Deactivate existing active splits
	if _, err := tx.Exec(ctx, `UPDATE workout_splits SET is_active = false WHERE user_id = $1`, userID); err != nil {
		return "", err
	}

	splitID := uuid.New().String()
	now := time.Now().UTC()
	if _, err := tx.Exec(ctx,
		`INSERT INTO workout_splits (id, user_id, name, source, is_active, is_generated, profile_version, last_regenerated_at)
		 VALUES ($1, $2, $3, 'generated', true, true, $4, $5)`,
		splitID, userID, plan.Name, plan.ProfileVersion, now); err != nil {
		return "", err
	}

	for _, day := range plan.Days {
		dayID := uuid.New().String()
		if _, err := tx.Exec(ctx,
			`INSERT INTO workout_split_days (id, split_id, day_order, name, is_rest, weekday)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			dayID, splitID, day.DayOrder, day.Name, day.IsRest, day.Weekday); err != nil {
			return "", err
		}
		for exIdx, ex := range day.Exercises {
			exRowID := uuid.New().String()
			var notesParam *string
			if ex.Notes != "" {
				n := ex.Notes
				notesParam = &n
			}
			var exIDParam *string
			if ex.ExerciseID != "" {
				var exists bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM exercises WHERE id = $1)`, ex.ExerciseID).Scan(&exists); err == nil && exists {
					idCopy := ex.ExerciseID
					exIDParam = &idCopy
				}
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO workout_split_exercises (id, split_day_id, exercise_order, exercise_name, target_sets, target_reps, notes, exercise_id)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				exRowID, dayID, exIdx+1, ex.ExerciseName, ex.TargetSets, ex.TargetReps, notesParam, exIDParam); err != nil {
				return "", err
			}
		}
	}

	return splitID, nil
}

func (s *Server) handleAcceptPlan(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	profile, err := loadUserProfile(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}
	plan := GeneratePlan(profile, canonicalPlanCatalog)

	var splitID string
	err = withTx(r.Context(), s.pool, func(tx *Tx) error {
		var txErr error
		splitID, txErr = persistGeneratedPlan(r.Context(), tx, userID, plan)
		return txErr
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to accept plan: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"split_id": splitID,
		"plan":     plan,
	})
}

func (s *Server) handleRegeneratePlan(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var lastRegen *time.Time
	err := s.pool.QueryRow(r.Context(),
		`SELECT last_regenerated_at FROM workout_splits
		 WHERE user_id = $1 AND is_generated = true AND last_regenerated_at IS NOT NULL
		 ORDER BY last_regenerated_at DESC LIMIT 1`, userID).Scan(&lastRegen)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "failed to check regeneration cooldown")
		return
	}
	if lastRegen != nil {
		elapsed := time.Since(*lastRegen)
		if elapsed < planRegenerateCooldown {
			remaining := int((planRegenerateCooldown - elapsed).Seconds())
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error":               "plan can only be regenerated once every 24 hours",
				"retry_after_seconds": remaining,
			})
			return
		}
	}

	profile, err := loadUserProfile(r.Context(), s.pool, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}
	plan := GeneratePlan(profile, canonicalPlanCatalog)

	var splitID string
	err = withTx(r.Context(), s.pool, func(tx *Tx) error {
		var txErr error
		splitID, txErr = persistGeneratedPlan(r.Context(), tx, userID, plan)
		return txErr
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to regenerate plan: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"split_id": splitID,
		"plan":     plan,
	})
}
