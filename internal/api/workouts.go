package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var errLabelRequired = errors.New("label is required for an ad-hoc session (no splitDayId given)")

// ---------------------------------------------------------------------
// Premade templates -- mirrors the codebase's existing precedent of
// hardcoded content arrays (e.g. the old CALISTHENICS_SKILLS list).
// ---------------------------------------------------------------------

type templateExercise struct {
	Name       string `json:"name"`
	TargetSets int    `json:"target_sets"`
	TargetReps string `json:"target_reps"`
	Notes      string `json:"notes,omitempty"`
}

type templateDay struct {
	Name      string             `json:"name"`
	Exercises []templateExercise `json:"exercises"`
}

type workoutTemplate struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	DaysPerWeek int           `json:"days_per_week"`
	Level       string        `json:"level"`
	Days        []templateDay `json:"days"`
}

func ex(name string, sets int, reps string) templateExercise {
	return templateExercise{Name: name, TargetSets: sets, TargetReps: reps}
}

var workoutTemplates = []workoutTemplate{
	{
		ID: "ppl-6day", Name: "Push/Pull/Legs", DaysPerWeek: 6, Level: "Intermediate",
		Description: "Push and pull movements separated from legs, each hit twice a week.",
		Days: []templateDay{
			{Name: "Push A", Exercises: []templateExercise{
				ex("Bench Press", 4, "6-8"), ex("Overhead Press", 3, "8-10"), ex("Incline Dumbbell Press", 3, "10-12"),
				ex("Lateral Raise", 3, "12-15"), ex("Triceps Pushdown", 3, "12-15"), ex("Skull Crushers", 3, "10-12"),
			}},
			{Name: "Pull A", Exercises: []templateExercise{
				ex("Deadlift", 3, "5"), ex("Pull-Ups", 4, "6-10"), ex("Barbell Row", 3, "8-10"),
				ex("Seated Cable Row", 3, "10-12"), ex("Face Pull", 3, "15"), ex("Barbell Curl", 3, "10-12"),
			}},
			{Name: "Legs A", Exercises: []templateExercise{
				ex("Back Squat", 4, "6-8"), ex("Romanian Deadlift", 3, "8-10"), ex("Leg Press", 3, "10-12"),
				ex("Leg Curl", 3, "12-15"), ex("Standing Calf Raise", 4, "12-15"), ex("Hanging Leg Raise", 3, "15"),
			}},
			{Name: "Push B", Exercises: []templateExercise{
				ex("Overhead Press", 4, "6-8"), ex("Incline Barbell Press", 3, "8-10"), ex("Flat Dumbbell Fly", 3, "12-15"),
				ex("Dips", 3, "10-12"), ex("Cable Lateral Raise", 3, "15"), ex("Overhead Triceps Extension", 3, "12"),
			}},
			{Name: "Pull B", Exercises: []templateExercise{
				ex("Weighted Pull-Ups", 4, "6-8"), ex("Pendlay Row", 3, "8-10"), ex("Lat Pulldown", 3, "10-12"),
				ex("Rear Delt Fly", 3, "15"), ex("Hammer Curl", 3, "10-12"), ex("EZ-Bar Curl", 3, "12"),
			}},
			{Name: "Legs B", Exercises: []templateExercise{
				ex("Front Squat", 4, "6-8"), ex("Walking Lunges", 3, "10/leg"), ex("Leg Extension", 3, "12-15"),
				ex("Seated Leg Curl", 3, "12-15"), ex("Seated Calf Raise", 4, "15"), ex("Cable Crunch", 3, "15"),
			}},
		},
	},
	{
		ID: "upper-lower-4day", Name: "Upper/Lower", DaysPerWeek: 4, Level: "Intermediate",
		Description: "Four days a week alternating upper- and lower-body sessions.",
		Days: []templateDay{
			{Name: "Upper A", Exercises: []templateExercise{
				ex("Bench Press", 4, "6-8"), ex("Barbell Row", 4, "6-8"), ex("Overhead Press", 3, "8-10"),
				ex("Lat Pulldown", 3, "10-12"), ex("Dumbbell Curl", 3, "10-12"), ex("Triceps Rope Pushdown", 3, "10-12"),
			}},
			{Name: "Lower A", Exercises: []templateExercise{
				ex("Back Squat", 4, "6-8"), ex("Romanian Deadlift", 3, "8-10"), ex("Leg Press", 3, "10-12"),
				ex("Standing Calf Raise", 4, "12-15"), ex("Hanging Knee Raise", 3, "15"),
			}},
			{Name: "Upper B", Exercises: []templateExercise{
				ex("Incline Dumbbell Press", 4, "8-10"), ex("Pull-Ups", 4, "6-10"), ex("Seated Dumbbell Shoulder Press", 3, "8-10"),
				ex("Seated Cable Row", 3, "10-12"), ex("Lateral Raise", 3, "15"), ex("EZ-Bar Curl", 3, "10-12"),
			}},
			{Name: "Lower B", Exercises: []templateExercise{
				ex("Deadlift", 4, "5"), ex("Front Squat", 3, "8"), ex("Walking Lunges", 3, "10/leg"),
				ex("Leg Curl", 3, "12-15"), ex("Seated Calf Raise", 4, "15"),
			}},
		},
	},
	{
		ID: "full-body-3day", Name: "Full Body", DaysPerWeek: 3, Level: "Beginner",
		Description: "Linear-progression style, the standard beginner recommendation.",
		Days: []templateDay{
			{Name: "Full Body A", Exercises: []templateExercise{
				ex("Back Squat", 3, "5"), ex("Bench Press", 3, "5"), ex("Barbell Row", 3, "8-10"), ex("Plank", 3, "30-45s"),
			}},
			{Name: "Full Body B", Exercises: []templateExercise{
				ex("Deadlift", 3, "5"), ex("Overhead Press", 3, "5"), ex("Lat Pulldown", 3, "10-12"), ex("Dumbbell Lunges", 3, "10/leg"),
			}},
			{Name: "Full Body C", Exercises: []templateExercise{
				ex("Front Squat", 3, "6-8"), ex("Incline Dumbbell Press", 3, "8-10"), ex("Pull-Ups", 3, "8-10"),
				ex("Leg Curl", 3, "12-15"), ex("Cable Crunch", 3, "15"),
			}},
		},
	},
	{
		ID: "bro-split-5day", Name: "Classic Bro Split", DaysPerWeek: 5, Level: "Intermediate/Advanced",
		Description: "One muscle group per day -- the classic bodybuilding template.",
		Days: []templateDay{
			{Name: "Chest", Exercises: []templateExercise{
				ex("Bench Press", 4, "8-10"), ex("Incline Dumbbell Press", 4, "10-12"), ex("Cable Fly", 3, "12-15"),
				ex("Dips", 3, "10-12"), ex("Push-Ups", 2, "AMRAP"),
			}},
			{Name: "Back", Exercises: []templateExercise{
				ex("Deadlift", 4, "6-8"), ex("Pull-Ups", 4, "8-10"), ex("Barbell Row", 4, "8-10"),
				ex("Lat Pulldown", 3, "10-12"), ex("Seated Cable Row", 3, "12"),
			}},
			{Name: "Shoulders", Exercises: []templateExercise{
				ex("Overhead Press", 4, "8-10"), ex("Lateral Raise", 4, "12-15"), ex("Rear Delt Fly", 3, "15"),
				ex("Front Raise", 3, "12-15"), ex("Barbell Shrug", 3, "12"),
			}},
			{Name: "Arms", Exercises: []templateExercise{
				ex("Barbell Curl", 4, "10-12"), ex("Close-Grip Bench Press", 4, "10-12"), ex("Hammer Curl", 3, "12"),
				ex("Triceps Pushdown", 3, "12-15"), ex("Preacher Curl", 3, "12"), ex("Overhead Triceps Extension", 3, "12"),
			}},
			{Name: "Legs", Exercises: []templateExercise{
				ex("Back Squat", 4, "8-10"), ex("Leg Press", 4, "10-12"), ex("Romanian Deadlift", 3, "10-12"),
				ex("Leg Extension", 3, "12-15"), ex("Leg Curl", 3, "12-15"), ex("Standing Calf Raise", 4, "15"),
			}},
		},
	},
	{
		ID: "arnold-6day", Name: "Arnold Split", DaysPerWeek: 6, Level: "Advanced",
		Description: "Antagonist-paired split popularized by Arnold Schwarzenegger's training.",
		Days: []templateDay{
			{Name: "Chest & Back (1)", Exercises: []templateExercise{
				ex("Bench Press", 4, "8-10"), ex("Pull-Ups", 4, "8-10"), ex("Incline Dumbbell Press", 3, "10-12"),
				ex("Barbell Row", 3, "10-12"), ex("Dumbbell Fly", 3, "12-15"), ex("Straight-Arm Pulldown", 3, "12-15"), ex("Dips", 3, "AMRAP"),
			}},
			{Name: "Shoulders & Arms (1)", Exercises: []templateExercise{
				ex("Seated Barbell Press", 4, "8-10"), ex("Lateral Raise", 3, "12-15"), ex("Rear Delt Fly", 3, "12-15"),
				ex("Barbell Curl", 4, "10-12"), ex("Close-Grip Bench Press", 4, "10-12"), ex("Cable Curl", 3, "12"), ex("Triceps Pushdown", 3, "12"),
			}},
			{Name: "Legs & Abs (1)", Exercises: []templateExercise{
				ex("Back Squat", 4, "8-10"), ex("Leg Press", 4, "10-12"), ex("Walking Lunges", 3, "10/leg"),
				ex("Leg Curl", 3, "12-15"), ex("Standing Calf Raise", 4, "15"), ex("Hanging Leg Raise", 3, "15"),
			}},
			{Name: "Chest & Back (2)", Exercises: []templateExercise{
				ex("Incline Barbell Press", 4, "8-10"), ex("Weighted Pull-Ups", 4, "8-10"), ex("Cable Fly", 3, "12-15"),
				ex("T-Bar Row", 3, "10-12"), ex("Pullover", 3, "12"), ex("Seated Cable Row", 3, "12"),
			}},
			{Name: "Shoulders & Arms (2)", Exercises: []templateExercise{
				ex("Arnold Press", 4, "8-10"), ex("Front Raise", 3, "12-15"), ex("Face Pull", 3, "15"),
				ex("Preacher Curl", 4, "10-12"), ex("Overhead Triceps Extension", 4, "10-12"), ex("Hammer Curl", 3, "12"),
			}},
			{Name: "Legs & Abs (2)", Exercises: []templateExercise{
				ex("Front Squat", 4, "8-10"), ex("Romanian Deadlift", 3, "10-12"), ex("Leg Extension", 3, "12-15"),
				ex("Seated Leg Curl", 3, "12-15"), ex("Seated Calf Raise", 4, "15"), ex("Cable Crunch", 3, "15"),
			}},
		},
	},
	{
		ID: "calisthenics-foundation", Name: "Calisthenics Foundation", DaysPerWeek: 3, Level: "Beginner",
		Description: "Master relative strength, push-up mastery, pull-ups, and midline stability.",
		Days: []templateDay{
			{Name: "Upper Push & Core", Exercises: []templateExercise{
				ex("Push-Ups", 3, "8-12"), ex("Pike Push-Ups", 3, "6-8"), ex("Dips", 3, "6-10"),
				ex("Plank", 3, "30-45s"), ex("Hollow Hold", 3, "20-30s"),
			}},
			{Name: "Upper Pull & Legs", Exercises: []templateExercise{
				ex("Pull-Ups", 3, "5-8"), ex("Inverted Rows", 3, "8-12"), ex("Bodyweight Squats", 3, "15-20"),
				ex("Walking Lunges", 3, "10/leg"), ex("Standing Calf Raise", 3, "15"),
			}},
			{Name: "Full Body & Conditioning", Exercises: []templateExercise{
				ex("Push-Ups", 3, "10-15"), ex("Chin-Ups", 3, "5-8"), ex("Dips", 3, "8-12"),
				ex("Hanging Knee Raise", 3, "12-15"), ex("Burpees", 3, "10"),
			}},
		},
	},
	{
		ID: "calisthenics-advanced", Name: "Calisthenics Advanced", DaysPerWeek: 4, Level: "Advanced",
		Description: "Elite bodyweight training featuring levers, planches, and handstand development.",
		Days: []templateDay{
			{Name: "Push & Balance", Exercises: []templateExercise{
				ex("Handstand Push-Ups", 4, "4-6"), ex("Planche Lean", 4, "15-20s"), ex("Ring Dips", 4, "8-10"),
				ex("Diamond Push-Ups", 3, "12-15"), ex("L-Sit", 3, "15-25s"),
			}},
			{Name: "Pull & Lever", Exercises: []templateExercise{
				ex("Muscle-Ups", 4, "3-5"), ex("Weighted Pull-Ups", 4, "6"), ex("Front Lever Hold", 4, "10-15s"),
				ex("Inverted Rows", 3, "12"), ex("Dragon Flag", 3, "8"),
			}},
			{Name: "Leg Power & Core", Exercises: []templateExercise{
				ex("Pistol Squats", 4, "6-8/leg"), ex("Shrimp Squats", 3, "6/leg"), ex("Jump Squats", 3, "12"),
				ex("Hanging Leg Raise", 4, "12"), ex("Ab Wheel Rollout", 3, "10"),
			}},
			{Name: "Freestyle & Agility", Exercises: []templateExercise{
				ex("Muscle-Ups", 3, "3-5"), ex("Archer Push-Ups", 3, "8/side"), ex("Archer Pull-Ups", 3, "6/side"),
				ex("V-Sit", 3, "10-15s"), ex("Burpees", 3, "15"),
			}},
		},
	},
	{
		ID: "hybrid-hunter", Name: "Hybrid Hunter", DaysPerWeek: 5, Level: "Intermediate",
		Description: "Barbell compound strength paired with calisthenics mastery and conditioning.",
		Days: []templateDay{
			{Name: "Heavy Push & Reps", Exercises: []templateExercise{
				ex("Bench Press", 4, "6-8"), ex("Overhead Press", 3, "8"), ex("Dips", 3, "10-12"),
				ex("Push-Ups", 3, "15-20"), ex("Lateral Raise", 3, "12-15"),
			}},
			{Name: "Heavy Pull & Grip", Exercises: []templateExercise{
				ex("Deadlift", 3, "5"), ex("Pull-Ups", 4, "6-8"), ex("Barbell Row", 3, "8-10"),
				ex("Chin-Ups", 3, "8-10"), ex("Face Pull", 3, "15"),
			}},
			{Name: "Legs & Explosiveness", Exercises: []templateExercise{
				ex("Back Squat", 4, "6-8"), ex("Romanian Deadlift", 3, "8-10"), ex("Bulgarian Split Squats", 3, "10/leg"),
				ex("Jump Rope", 3, "60s"), ex("Plank", 3, "45s"),
			}},
			{Name: "Calisthenics Power", Exercises: []templateExercise{
				ex("Weighted Pull-Ups", 4, "5"), ex("Ring Dips", 4, "8-10"), ex("Pike Push-Ups", 3, "8-10"),
				ex("Hanging Leg Raise", 3, "12"),
			}},
			{Name: "Hunter Conditioning", Exercises: []templateExercise{
				ex("Dumbbell Lunges", 3, "12/leg"), ex("Burpees", 4, "15"), ex("Mountain Climbers", 3, "45s"),
				ex("Run KM", 1, "5km"), ex("Hollow Hold", 3, "30s"),
			}},
		},
	},
	{
		ID: "home-dumbbell-only", Name: "Home Dumbbell Only", DaysPerWeek: 3, Level: "Beginner/Intermediate",
		Description: "Complete full-body hypertrophy training using only a pair of dumbbells.",
		Days: []templateDay{
			{Name: "Dumbbell Upper", Exercises: []templateExercise{
				ex("Incline Dumbbell Press", 4, "8-10"), ex("Flat Dumbbell Fly", 3, "10-12"), ex("Dumbbell Row", 4, "10-12"),
				ex("Seated Dumbbell Shoulder Press", 3, "8-10"), ex("Lateral Raise", 3, "12-15"), ex("Dumbbell Curl", 3, "10-12"),
				ex("Overhead Triceps Extension", 3, "10-12"),
			}},
			{Name: "Dumbbell Lower & Core", Exercises: []templateExercise{
				ex("Goblet Squat", 4, "10-12"), ex("Romanian Deadlift", 3, "10-12"), ex("Dumbbell Lunges", 3, "10/leg"),
				ex("Standing Calf Raise", 4, "15"), ex("Russian Twist", 3, "20"), ex("Plank", 3, "45s"),
			}},
			{Name: "Dumbbell Full Body", Exercises: []templateExercise{
				ex("Arnold Press", 3, "8-10"), ex("Incline Dumbbell Press", 3, "10"), ex("Dumbbell Row", 3, "10"),
				ex("Bulgarian Split Squats", 3, "8/leg"), ex("Hammer Curl", 3, "12"), ex("Skull Crushers", 3, "12"),
			}},
		},
	},
}

func findTemplate(id string) (workoutTemplate, bool) {
	for _, t := range workoutTemplates {
		if t.ID == id {
			return t, true
		}
	}
	return workoutTemplate{}, false
}

type templateSummary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DaysPerWeek int    `json:"days_per_week"`
	Level       string `json:"level"`
}

func (s *Server) handleListWorkoutTemplates(w http.ResponseWriter, r *http.Request) {
	summaries := make([]templateSummary, 0, len(workoutTemplates))
	for _, t := range workoutTemplates {
		summaries = append(summaries, templateSummary{t.ID, t.Name, t.Description, t.DaysPerWeek, t.Level})
	}
	writeJSON(w, http.StatusOK, summaries)
}

func (s *Server) handleGetWorkoutTemplate(w http.ResponseWriter, r *http.Request) {
	t, ok := findTemplate(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "template not found")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// ---------------------------------------------------------------------
// Exercises Catalog & Helpers
// ---------------------------------------------------------------------

type CatalogExercise struct {
	ID              string   `json:"id"`
	Slug            string   `json:"slug"`
	Name            string   `json:"name"`
	Aliases         []string `json:"aliases"`
	MuscleGroup     string   `json:"muscle_group"`
	SecondaryGroups []string `json:"secondary_groups"`
	Equipment       string   `json:"equipment"`
	Category        string   `json:"category"`
	IsBodyweight    bool     `json:"is_bodyweight"`
	IsTimed         bool     `json:"is_timed"`
	StatType        string   `json:"stat_type"`
}

func resolveExercise(ctx context.Context, db dbExecutor, name string, explicitID *string) (*string, error) {
	if explicitID != nil && *explicitID != "" {
		var exists bool
		err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM exercises WHERE id = $1)`, *explicitID).Scan(&exists)
		if err == nil && exists {
			return explicitID, nil
		}
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, nil
	}
	var id string
	err := db.QueryRow(ctx, `SELECT id FROM exercises WHERE lower(name) = lower($1) LIMIT 1`, trimmed).Scan(&id)
	if err == nil {
		return &id, nil
	}
	err = db.QueryRow(ctx, `SELECT id FROM exercises WHERE JSON_CONTAINS(lower(aliases), JSON_QUOTE(lower($1))) LIMIT 1`, trimmed).Scan(&id)
	if err == nil {
		return &id, nil
	}
	return nil, nil
}

func (s *Server) handleListExercises(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("q"))
	category := strings.TrimSpace(q.Get("category"))
	muscleGroup := strings.TrimSpace(q.Get("muscle_group"))
	limit := parseIntOrDefault(q.Get("limit"), 100, 1, 200)
	offset := parseIntOrDefault(q.Get("offset"), 0, 0, 1_000_000)

	query := `SELECT id, slug, name, aliases, muscle_group, secondary_groups, equipment, category, is_bodyweight, is_timed, stat_type FROM exercises WHERE 1=1`
	var args []any
	if search != "" {
		args = append(args, "%"+strings.ToLower(search)+"%")
		query += fmt.Sprintf(` AND (lower(name) LIKE $%d OR lower(slug) LIKE $%d OR lower(CAST(aliases AS CHAR)) LIKE $%d)`, len(args), len(args), len(args))
	}
	if category != "" {
		args = append(args, strings.ToLower(category))
		query += fmt.Sprintf(` AND lower(category) = $%d`, len(args))
	}
	if muscleGroup != "" {
		args = append(args, strings.ToLower(muscleGroup))
		query += fmt.Sprintf(` AND lower(muscle_group) = $%d`, len(args))
	}
	query += fmt.Sprintf(" ORDER BY name LIMIT %d OFFSET %d", limit, offset)

	rows, err := s.pool.Query(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list exercises: "+err.Error())
		return
	}
	defer rows.Close()

	catalog := []CatalogExercise{}
	for rows.Next() {
		var ce CatalogExercise
		var rawAliases, rawSecondary []byte
		if err := rows.Scan(&ce.ID, &ce.Slug, &ce.Name, &rawAliases, &ce.MuscleGroup, &rawSecondary, &ce.Equipment, &ce.Category, &ce.IsBodyweight, &ce.IsTimed, &ce.StatType); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan exercises")
			return
		}
		if len(rawAliases) > 0 {
			_ = json.Unmarshal(rawAliases, &ce.Aliases)
		}
		if ce.Aliases == nil {
			ce.Aliases = []string{}
		}
		if len(rawSecondary) > 0 {
			_ = json.Unmarshal(rawSecondary, &ce.SecondaryGroups)
		}
		if ce.SecondaryGroups == nil {
			ce.SecondaryGroups = []string{}
		}
		catalog = append(catalog, ce)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read exercises")
		return
	}
	writeJSON(w, http.StatusOK, catalog)
}

// ---------------------------------------------------------------------
// Splits / days / exercises -- shared response shapes and helpers
// ---------------------------------------------------------------------

type exerciseResponse struct {
	ID         string  `json:"id"`
	ExerciseID *string `json:"exercise_id,omitempty"`
	Name       string  `json:"name"`
	TargetSets int     `json:"target_sets"`
	TargetReps string  `json:"target_reps"`
	Notes      string  `json:"notes"`
	Order      int     `json:"order"`
}

type dayResponse struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Order     int                `json:"order"`
	Weekday   *int               `json:"weekday,omitempty"`
	IsRest    bool               `json:"is_rest"`
	Exercises []exerciseResponse `json:"exercises"`
}

type splitResponse struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Source    string        `json:"source"`
	IsActive  bool          `json:"is_active"`
	NextDayID *string       `json:"next_day_id,omitempty"`
	Days      []dayResponse `json:"days"`
}

type splitSummaryResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Source   string `json:"source"`
	IsActive bool   `json:"is_active"`
	DayCount int    `json:"day_count"`
}

func ownsSplit(ctx context.Context, db dbExecutor, splitID, userID string) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM workout_splits WHERE id = $1 AND user_id = $2)`, splitID, userID).Scan(&exists)
	return exists, err
}

func ownsDay(ctx context.Context, db dbExecutor, splitID, dayID, userID string) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx,
		`SELECT EXISTS(
			SELECT 1 FROM workout_split_days d
			JOIN workout_splits s ON s.id = d.split_id
			WHERE d.id = $1 AND d.split_id = $2 AND s.user_id = $3
		)`, dayID, splitID, userID).Scan(&exists)
	return exists, err
}

// daySplitAndOwner resolves a bare day id to its split id and owning user,
// used when logging a session against a day without the split id in hand.
func daySplitAndOwner(ctx context.Context, db dbExecutor, dayID string) (splitID, userID string, err error) {
	err = db.QueryRow(ctx,
		`SELECT d.split_id, s.user_id FROM workout_split_days d
		 JOIN workout_splits s ON s.id = d.split_id WHERE d.id = $1`, dayID).Scan(&splitID, &userID)
	return splitID, userID, err
}

func loadSplitDetail(ctx context.Context, db dbExecutor, splitID string) (splitResponse, error) {
	var sr splitResponse
	if err := db.QueryRow(ctx,
		`SELECT id, name, source, is_active FROM workout_splits WHERE id = $1`, splitID).
		Scan(&sr.ID, &sr.Name, &sr.Source, &sr.IsActive); err != nil {
		return splitResponse{}, err
	}

	dayRows, err := db.Query(ctx,
		`SELECT id, name, day_order, weekday, is_rest FROM workout_split_days WHERE split_id = $1 ORDER BY day_order`, splitID)
	if err != nil {
		return splitResponse{}, err
	}
	sr.Days = []dayResponse{}
	for dayRows.Next() {
		var d dayResponse
		if err := dayRows.Scan(&d.ID, &d.Name, &d.Order, &d.Weekday, &d.IsRest); err != nil {
			dayRows.Close()
			return splitResponse{}, err
		}
		d.Exercises = []exerciseResponse{}
		sr.Days = append(sr.Days, d)
	}
	dayErr := dayRows.Err()
	dayRows.Close()
	if dayErr != nil {
		return splitResponse{}, dayErr
	}

	for i := range sr.Days {
		exRows, err := db.Query(ctx,
			`SELECT id, exercise_id, exercise_name, target_sets, target_reps, notes, exercise_order
			 FROM workout_split_exercises WHERE split_day_id = $1 ORDER BY exercise_order`, sr.Days[i].ID)
		if err != nil {
			return splitResponse{}, err
		}
		for exRows.Next() {
			var e exerciseResponse
			var notes *string
			if err := exRows.Scan(&e.ID, &e.ExerciseID, &e.Name, &e.TargetSets, &e.TargetReps, &notes, &e.Order); err != nil {
				exRows.Close()
				return splitResponse{}, err
			}
			if notes != nil {
				e.Notes = *notes
			}
			sr.Days[i].Exercises = append(sr.Days[i].Exercises, e)
		}
		exErr := exRows.Err()
		exRows.Close()
		if exErr != nil {
			return splitResponse{}, exErr
		}
	}

	if len(sr.Days) > 0 {
		var lastDayID sql.NullString
		_ = db.QueryRow(ctx,
			`SELECT split_day_id FROM workout_sessions WHERE split_id = $1 AND split_day_id IS NOT NULL ORDER BY session_date DESC, created_at DESC LIMIT 1`,
			splitID).Scan(&lastDayID)
		nextIdx := 0
		if lastDayID.Valid {
			for idx, d := range sr.Days {
				if d.ID == lastDayID.String {
					nextIdx = (idx + 1) % len(sr.Days)
					break
				}
			}
		}
		sr.NextDayID = &sr.Days[nextIdx].ID
	}

	return sr, nil
}

// renumberDays/renumberExercises compact day_order/exercise_order back to a
// dense 1..N sequence after a delete. Two-phase (negative, then positive) so
// a single UPDATE never collides with the UNIQUE(split_id, day_order) /
// UNIQUE(split_day_id, exercise_order) constraint mid-statement.
func renumberDays(ctx context.Context, tx *Tx, splitID string) error {
	rows, err := tx.Query(ctx, `SELECT id FROM workout_split_days WHERE split_id = $1 ORDER BY day_order`, splitID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for i, id := range ids {
		if _, err := tx.Exec(ctx, `UPDATE workout_split_days SET day_order = $1 WHERE id = $2`, -(i + 1), id); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE workout_split_days SET day_order = -day_order WHERE split_id = $1 AND day_order < 0`, splitID)
	return err
}

func renumberExercises(ctx context.Context, tx *Tx, dayID string) error {
	rows, err := tx.Query(ctx, `SELECT id FROM workout_split_exercises WHERE split_day_id = $1 ORDER BY exercise_order`, dayID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for i, id := range ids {
		if _, err := tx.Exec(ctx, `UPDATE workout_split_exercises SET exercise_order = $1 WHERE id = $2`, -(i + 1), id); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE workout_split_exercises SET exercise_order = -exercise_order WHERE split_day_id = $1 AND exercise_order < 0`, dayID)
	return err
}

// ---------------------------------------------------------------------
// Split handlers
// ---------------------------------------------------------------------

func (s *Server) handleListWorkoutSplits(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	rows, err := s.pool.Query(r.Context(), `
		SELECT s.id, s.name, s.source, s.is_active, COUNT(d.id)
		FROM workout_splits s
		LEFT JOIN workout_split_days d ON d.split_id = s.id
		WHERE s.user_id = $1
		GROUP BY s.id, s.name, s.source, s.is_active
		ORDER BY s.created_at`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load splits")
		return
	}
	defer rows.Close()

	splits := []splitSummaryResponse{}
	for rows.Next() {
		var sm splitSummaryResponse
		if err := rows.Scan(&sm.ID, &sm.Name, &sm.Source, &sm.IsActive, &sm.DayCount); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load splits")
			return
		}
		splits = append(splits, sm)
	}
	writeJSON(w, http.StatusOK, splits)
}

func (s *Server) handleCreateWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	splitID := uuid.New().String()
	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO workout_splits (id, user_id, name, source) VALUES ($1,$2,$3,'custom')`,
		splitID, userID, name); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create split")
		return
	}

	detail, err := loadSplitDetail(r.Context(), s.pool, splitID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create split")
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

func (s *Server) handleCloneWorkoutTemplate(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	t, ok := findTemplate(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "template not found")
		return
	}

	splitID := uuid.New().String()
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		if _, err := tx.Exec(r.Context(),
			`INSERT INTO workout_splits (id, user_id, name, source, source_template_id) VALUES ($1,$2,$3,'premade',$4)`,
			splitID, userID, t.Name, t.ID); err != nil {
			return fmt.Errorf("create split: %w", err)
		}

		for dayIdx, day := range t.Days {
			dayID := uuid.New().String()
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO workout_split_days (id, split_id, day_order, name, is_rest) VALUES ($1,$2,$3,$4,false)`,
				dayID, splitID, dayIdx+1, day.Name); err != nil {
				return fmt.Errorf("create day: %w", err)
			}
			for exIdx, exercise := range day.Exercises {
				exID := uuid.New().String()
				catalogID, _ := resolveExercise(r.Context(), tx, exercise.Name, nil)
				if _, err := tx.Exec(r.Context(),
					`INSERT INTO workout_split_exercises (id, split_day_id, exercise_order, exercise_id, exercise_name, target_sets, target_reps, notes)
					 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
					exID, dayID, exIdx+1, catalogID, exercise.Name, exercise.TargetSets, exercise.TargetReps, nullableString(exercise.Notes)); err != nil {
					return fmt.Errorf("create exercise: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to clone template")
		return
	}

	detail, err := loadSplitDetail(r.Context(), s.pool, splitID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load cloned split")
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

func (s *Server) handleGetActiveWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var splitID string
	err := s.pool.QueryRow(r.Context(),
		`SELECT id FROM workout_splits WHERE user_id = $1 AND is_active`, userID).Scan(&splitID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "no active split")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load active split")
		return
	}

	detail, err := loadSplitDetail(r.Context(), s.pool, splitID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load active split")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleGetWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")

	owns, err := ownsSplit(r.Context(), s.pool, splitID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load split")
		return
	}
	if !owns {
		writeError(w, http.StatusNotFound, "split not found")
		return
	}

	detail, err := loadSplitDetail(r.Context(), s.pool, splitID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load split")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleUpdateWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")

	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	tag, err := s.pool.Exec(r.Context(),
		`UPDATE workout_splits SET name = $3, updated_at = now() WHERE id = $1 AND user_id = $2`, splitID, userID, name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update split")
		return
	}
	if rowsAffected(tag) == 0 {
		writeError(w, http.StatusNotFound, "split not found")
		return
	}

	detail, err := loadSplitDetail(r.Context(), s.pool, splitID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update split")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleDeleteWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(), `DELETE FROM workout_splits WHERE id = $1 AND user_id = $2`, splitID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete split")
		return
	}
	if rowsAffected(tag) == 0 {
		writeError(w, http.StatusNotFound, "split not found")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) handleActivateWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsSplit(r.Context(), tx, splitID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}
		if _, err := tx.Exec(r.Context(),
			`UPDATE workout_splits SET is_active = false WHERE user_id = $1 AND is_active`, userID); err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(),
			`UPDATE workout_splits SET is_active = true, updated_at = now() WHERE id = $1`, splitID)
		return err
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "split not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to activate split")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) handleDeactivateWorkoutSplit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	if _, err := s.pool.Exec(r.Context(),
		`UPDATE workout_splits SET is_active = false WHERE user_id = $1 AND is_active`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to deactivate split")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

// ---------------------------------------------------------------------
// Day handlers
// ---------------------------------------------------------------------

func (s *Server) handleAddSplitDay(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")

	var req struct {
		Name   string `json:"name"`
		IsRest *bool  `json:"isRest"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	isRest := false
	if req.IsRest != nil {
		isRest = *req.IsRest
	}

	var day dayResponse
	day.Exercises = []exerciseResponse{}
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsSplit(r.Context(), tx, splitID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}

		var nextOrder int
		if err := tx.QueryRow(r.Context(),
			`SELECT COALESCE(MAX(day_order),0)+1 FROM workout_split_days WHERE split_id = $1`, splitID).Scan(&nextOrder); err != nil {
			return err
		}
		day.ID = uuid.New().String()
		day.Name = name
		day.Order = nextOrder
		day.IsRest = isRest
		_, err = tx.Exec(r.Context(),
			`INSERT INTO workout_split_days (id, split_id, day_order, name, is_rest) VALUES ($1,$2,$3,$4,$5)`,
			day.ID, splitID, nextOrder, name, isRest)
		return err
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "split not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add day")
		return
	}
	writeJSON(w, http.StatusCreated, day)
}

func (s *Server) handleUpdateSplitDay(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")
	dayID := r.PathValue("dayId")

	var req struct {
		Name   *string `json:"name"`
		IsRest *bool   `json:"isRest"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var day dayResponse
	day.Exercises = []exerciseResponse{}
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsDay(r.Context(), tx, splitID, dayID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}
		day.ID = dayID
		var curName string
		var curOrder int
		var curRest bool
		if err := tx.QueryRow(r.Context(),
			`SELECT name, day_order, is_rest FROM workout_split_days WHERE id = $1`, dayID).Scan(&curName, &curOrder, &curRest); err != nil {
			return err
		}
		if req.Name != nil {
			trimmed := strings.TrimSpace(*req.Name)
			if trimmed != "" {
				curName = trimmed
			}
		}
		if req.IsRest != nil {
			curRest = *req.IsRest
		}
		day.Name = curName
		day.Order = curOrder
		day.IsRest = curRest

		_, err = tx.Exec(r.Context(),
			`UPDATE workout_split_days SET name = $2, is_rest = $3 WHERE id = $1`, dayID, curName, curRest)
		return err
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "day not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update day")
		return
	}
	writeJSON(w, http.StatusOK, day)
}

func (s *Server) handleDeleteSplitDay(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")
	dayID := r.PathValue("dayId")

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsDay(r.Context(), tx, splitID, dayID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM workout_split_days WHERE id = $1`, dayID); err != nil {
			return err
		}
		return renumberDays(r.Context(), tx, splitID)
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "day not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete day")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) handleReorderSplitDays(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")

	var req struct {
		OrderedDayIDs []string `json:"orderedDayIds"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsSplit(r.Context(), tx, splitID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}
		for i, dayID := range req.OrderedDayIDs {
			if _, err := tx.Exec(r.Context(),
				`UPDATE workout_split_days SET day_order = $3 WHERE id = $1 AND split_id = $2`, dayID, splitID, -(i + 1)); err != nil {
				return err
			}
		}
		for i, dayID := range req.OrderedDayIDs {
			if _, err := tx.Exec(r.Context(),
				`UPDATE workout_split_days SET day_order = $3 WHERE id = $1 AND split_id = $2`, dayID, splitID, i+1); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "split not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reorder days")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

// ---------------------------------------------------------------------
// Exercise handlers
// ---------------------------------------------------------------------

func (s *Server) handleAddSplitExercise(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")
	dayID := r.PathValue("dayId")

	var req struct {
		ExerciseID *string `json:"exerciseId"`
		Name       string  `json:"name"`
		TargetSets int     `json:"targetSets"`
		TargetReps string  `json:"targetReps"`
		Notes      string  `json:"notes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || req.TargetSets < 1 || strings.TrimSpace(req.TargetReps) == "" {
		writeError(w, http.StatusBadRequest, "name, targetSets (>=1) and targetReps are required")
		return
	}

	var e exerciseResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsDay(r.Context(), tx, splitID, dayID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}

		resolvedCatalogID, _ := resolveExercise(r.Context(), tx, name, req.ExerciseID)

		var nextOrder int
		if err := tx.QueryRow(r.Context(),
			`SELECT COALESCE(MAX(exercise_order),0)+1 FROM workout_split_exercises WHERE split_day_id = $1`, dayID).
			Scan(&nextOrder); err != nil {
			return err
		}
		e.ID = uuid.New().String()
		e.ExerciseID = resolvedCatalogID
		e.Name = name
		e.TargetSets = req.TargetSets
		e.TargetReps = req.TargetReps
		e.Notes = req.Notes
		e.Order = nextOrder
		_, err = tx.Exec(r.Context(),
			`INSERT INTO workout_split_exercises (id, split_day_id, exercise_order, exercise_id, exercise_name, target_sets, target_reps, notes)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			e.ID, dayID, nextOrder, resolvedCatalogID, name, req.TargetSets, req.TargetReps, nullableString(req.Notes))
		return err
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "day not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add exercise")
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) handleUpdateSplitExercise(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")
	dayID := r.PathValue("dayId")
	exID := r.PathValue("exId")

	var req struct {
		Name       *string `json:"name"`
		TargetSets *int    `json:"targetSets"`
		TargetReps *string `json:"targetReps"`
		Notes      *string `json:"notes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var e exerciseResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsDay(r.Context(), tx, splitID, dayID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}

		var curName, curReps string
		var curSets, curOrder int
		var curNotes *string
		scanErr := tx.QueryRow(r.Context(),
			`SELECT exercise_name, target_sets, target_reps, notes, exercise_order FROM workout_split_exercises WHERE id = $1 AND split_day_id = $2`,
			exID, dayID).Scan(&curName, &curSets, &curReps, &curNotes, &curOrder)
		if errors.Is(scanErr, sql.ErrNoRows) {
			return errNotFound
		}
		if scanErr != nil {
			return scanErr
		}

		if req.Name != nil {
			curName = strings.TrimSpace(*req.Name)
		}
		if req.TargetSets != nil {
			curSets = *req.TargetSets
		}
		if req.TargetReps != nil {
			curReps = *req.TargetReps
		}
		var notesParam any
		switch {
		case req.Notes != nil:
			notesParam = nullableString(*req.Notes)
		case curNotes != nil:
			notesParam = *curNotes
		}

		if _, err := tx.Exec(r.Context(),
			`UPDATE workout_split_exercises SET exercise_name=$3, target_sets=$4, target_reps=$5, notes=$6
			 WHERE id = $1 AND split_day_id = $2`,
			exID, dayID, curName, curSets, curReps, notesParam); err != nil {
			return err
		}
		e.ID = exID
		e.Name = curName
		e.TargetSets = curSets
		e.TargetReps = curReps
		if req.Notes != nil {
			e.Notes = *req.Notes
		} else if curNotes != nil {
			e.Notes = *curNotes
		}
		e.Order = curOrder
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "exercise not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update exercise")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) handleDeleteSplitExercise(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")
	dayID := r.PathValue("dayId")
	exID := r.PathValue("exId")

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsDay(r.Context(), tx, splitID, dayID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}
		tag, err := tx.Exec(r.Context(), `DELETE FROM workout_split_exercises WHERE id = $1 AND split_day_id = $2`, exID, dayID)
		if err != nil {
			return err
		}
		if rowsAffected(tag) == 0 {
			return errNotFound
		}
		return renumberExercises(r.Context(), tx, dayID)
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "exercise not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete exercise")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) handleReorderSplitExercises(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	splitID := r.PathValue("id")
	dayID := r.PathValue("dayId")

	var req struct {
		OrderedExerciseIDs []string `json:"orderedExerciseIds"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		owns, err := ownsDay(r.Context(), tx, splitID, dayID, userID)
		if err != nil {
			return err
		}
		if !owns {
			return errNotFound
		}
		for i, exID := range req.OrderedExerciseIDs {
			if _, err := tx.Exec(r.Context(),
				`UPDATE workout_split_exercises SET exercise_order = $3 WHERE id = $1 AND split_day_id = $2`, exID, dayID, -(i + 1)); err != nil {
				return err
			}
		}
		for i, exID := range req.OrderedExerciseIDs {
			if _, err := tx.Exec(r.Context(),
				`UPDATE workout_split_exercises SET exercise_order = $3 WHERE id = $1 AND split_day_id = $2`, exID, dayID, i+1); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "day not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reorder exercises")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

// ---------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------

type sessionSetRequest struct {
	ExerciseID      *string  `json:"exerciseId"`
	ExerciseName    string   `json:"exerciseName"`
	SetNumber       int      `json:"setNumber"`
	Reps            int      `json:"reps"`
	WeightKg        *float64 `json:"weightKg"`
	DurationSeconds *int     `json:"durationSeconds"`
	RPE             *float64 `json:"rpe"`
	SetType         string   `json:"setType"`
}

type logSessionRequest struct {
	SplitDayID      *string             `json:"splitDayId"`
	SplitID         *string             `json:"splitId"`
	Label           string              `json:"label"`
	SessionDate     string              `json:"sessionDate"`
	Notes           string              `json:"notes"`
	StartedAt       *time.Time          `json:"startedAt"`
	EndedAt         *time.Time          `json:"endedAt"`
	BodyweightKg    *float64            `json:"bodyweightKg"`
	ClientRequestID *string             `json:"clientRequestId"`
	Sets            []sessionSetRequest `json:"sets"`
}

type PRRecord struct {
	ExerciseName  string  `json:"exercise_name"`
	PRType        string  `json:"pr_type"`
	PreviousValue float64 `json:"previous_value"`
	NewValue      float64 `json:"new_value"`
}

type sessionSetResponse struct {
	ID              string   `json:"id"`
	ExerciseID      *string  `json:"exercise_id,omitempty"`
	ExerciseName    string   `json:"exercise_name"`
	SetNumber       int      `json:"set_number"`
	Reps            int      `json:"reps"`
	WeightKg        *float64 `json:"weight_kg"`
	DurationSeconds *int     `json:"duration_seconds,omitempty"`
	RPE             *float64 `json:"rpe,omitempty"`
	SetType         string   `json:"set_type"`
	IsPR            bool     `json:"is_pr"`
	PRType          *string  `json:"pr_type,omitempty"`
}

type sessionResponse struct {
	ID              string               `json:"id"`
	SplitID         *string              `json:"split_id"`
	SplitDayID      *string              `json:"split_day_id"`
	DayLabel        string               `json:"day_label"`
	SessionDate     string               `json:"session_date"`
	Notes           string               `json:"notes"`
	StartedAt       *time.Time           `json:"started_at,omitempty"`
	EndedAt         *time.Time           `json:"ended_at,omitempty"`
	BodyweightKg    *float64             `json:"bodyweight_kg,omitempty"`
	ClientRequestID *string              `json:"client_request_id,omitempty"`
	TotalVolume     float64              `json:"total_volume"`
	TotalSets       int                  `json:"total_sets"`
	NextDayID       *string              `json:"next_day_id,omitempty"`
	NewPRs          []PRRecord           `json:"new_prs,omitempty"`
	Sets            []sessionSetResponse `json:"sets"`
	XPGained        int                  `json:"xp_gained,omitempty"`
	XP              int                  `json:"xp,omitempty"`
	Level           int                  `json:"level,omitempty"`
	XPIntoLevel     int                  `json:"xp_into_level,omitempty"`
	XPForNextLevel  int                  `json:"xp_for_next_level,omitempty"`
	OldLevel        int                  `json:"old_level,omitempty"`
	NewLevel        int                  `json:"new_level,omitempty"`
	OldRank         string               `json:"old_rank,omitempty"`
	NewRank         string               `json:"new_rank,omitempty"`
}

func (s *Server) handleLogWorkoutSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req logSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Idempotent client_request_id check
	if req.ClientRequestID != nil && strings.TrimSpace(*req.ClientRequestID) != "" {
		trimmedReqID := strings.TrimSpace(*req.ClientRequestID)
		var existingID string
		err := s.pool.QueryRow(r.Context(),
			`SELECT id FROM workout_sessions WHERE user_id = $1 AND client_request_id = $2`, userID, trimmedReqID).Scan(&existingID)
		if err == nil {
			existingSession, err := loadSessionDetail(r.Context(), s.pool, existingID)
			if err == nil {
				writeJSON(w, http.StatusOK, existingSession)
				return
			}
		}
	}

	sessDate, err := time.Parse("2006-01-02", req.SessionDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "sessionDate must be YYYY-MM-DD")
		return
	}
	now := time.Now()
	if sessDate.After(now.AddDate(0, 0, 1)) {
		writeError(w, http.StatusBadRequest, "sessionDate cannot be in the future")
		return
	}
	if sessDate.Before(now.AddDate(-1, 0, 0)) {
		writeError(w, http.StatusBadRequest, "sessionDate cannot be more than 1 year in the past")
		return
	}

	if len(req.Sets) > 300 {
		writeError(w, http.StatusBadRequest, "session cannot have more than 300 sets")
		return
	}
	uniqueExercises := make(map[string]bool)
	for _, set := range req.Sets {
		name := strings.TrimSpace(set.ExerciseName)
		if name == "" {
			writeError(w, http.StatusBadRequest, "exerciseName cannot be empty")
			return
		}
		uniqueExercises[strings.ToLower(name)] = true
		if set.SetNumber < 1 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid set number %d (must be >= 1)", set.SetNumber))
			return
		}
		if set.Reps < 0 || set.Reps > 1000 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid reps %d for %s (must be between 0 and 1000)", set.Reps, name))
			return
		}
		if set.WeightKg != nil && (*set.WeightKg < 0 || *set.WeightKg > 1000) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid weight %.1f kg for %s (must be between 0 and 1000)", *set.WeightKg, name))
			return
		}
		if set.DurationSeconds != nil && (*set.DurationSeconds < 0 || *set.DurationSeconds > 86400) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid duration %d seconds for %s (must be between 0 and 86400)", *set.DurationSeconds, name))
			return
		}
		if set.RPE != nil && (*set.RPE < 1.0 || *set.RPE > 10.0) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid RPE %.1f for %s (must be between 1.0 and 10.0)", *set.RPE, name))
			return
		}
	}
	if len(uniqueExercises) > 60 {
		writeError(w, http.StatusBadRequest, "session cannot have more than 60 unique exercises")
		return
	}

	dayLabel := strings.TrimSpace(req.Label)

	var resp sessionResponse
	var prRecords []PRRecord

	err = withTx(r.Context(), s.pool, func(tx *Tx) error {
		if req.SplitDayID != nil {
			var activeSplitID string
			err := tx.QueryRow(r.Context(),
				`SELECT s.id FROM workout_splits s
				 JOIN workout_split_days d ON d.split_id = s.id
				 WHERE d.id = $1 AND s.user_id = $2 AND s.is_active = true`, *req.SplitDayID, userID).Scan(&activeSplitID)
			if errors.Is(err, sql.ErrNoRows) {
				return errors.New("splitDayId does not belong to user's active split")
			}
			if err != nil {
				return err
			}
			req.SplitID = &activeSplitID

			if dayLabel == "" {
				if err := tx.QueryRow(r.Context(),
					`SELECT name FROM workout_split_days WHERE id = $1`, *req.SplitDayID).Scan(&dayLabel); err != nil {
					return err
				}
			}
		} else if dayLabel == "" {
			return errLabelRequired
		}

		if req.SplitID != nil {
			owns, err := ownsSplit(r.Context(), tx, *req.SplitID, userID)
			if err != nil {
				return err
			}
			if !owns {
				return errNotFound
			}
		}

		sessionID := uuid.New().String()
		if _, err := tx.Exec(r.Context(),
			`INSERT INTO workout_sessions (id, user_id, split_id, split_day_id, day_label, session_date, notes, started_at, ended_at, bodyweight_kg, client_request_id)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			sessionID, userID, req.SplitID, req.SplitDayID, dayLabel, req.SessionDate, nullableString(req.Notes), req.StartedAt, req.EndedAt, req.BodyweightKg, req.ClientRequestID); err != nil {
			return fmt.Errorf("create session: %w", err)
		}

		// Calculate PRs per unique exercise
		for exNameLower := range uniqueExercises {
			var origName string
			for _, st := range req.Sets {
				if strings.ToLower(st.ExerciseName) == exNameLower {
					origName = st.ExerciseName
					break
				}
			}
			catalogID, _ := resolveExercise(r.Context(), tx, origName, nil)

			// Prior bests
			var priorMaxWeight, priorMaxReps float64
			_ = tx.QueryRow(r.Context(), `
				SELECT COALESCE(MAX(weight_kg), 0), COALESCE(MAX(reps), 0)
				FROM workout_session_sets
				WHERE user_id = $1 AND (lower(exercise_name) = lower($2) OR (exercise_id IS NOT NULL AND exercise_id = $3))`,
				userID, origName, catalogID).Scan(&priorMaxWeight, &priorMaxReps)

			var priorMax1RM float64
			rmRows, err := tx.Query(r.Context(), `
				SELECT weight_kg, reps FROM workout_session_sets
				WHERE user_id = $1 AND (lower(exercise_name) = lower($2) OR (exercise_id IS NOT NULL AND exercise_id = $3))
				  AND weight_kg > 0 AND reps >= 1 AND reps <= 10`, userID, origName, catalogID)
			if err == nil {
				for rmRows.Next() {
					var w float64
					var r int
					if err := rmRows.Scan(&w, &r); err == nil {
						val := w * (1.0 + float64(r)/30.0)
						if val > priorMax1RM {
							priorMax1RM = val
						}
					}
				}
				rmRows.Close()
			}

			// New bests in this session
			var newMaxWeight, newMaxReps, newMax1RM float64
			for _, st := range req.Sets {
				if strings.ToLower(st.ExerciseName) == exNameLower {
					if st.WeightKg != nil && *st.WeightKg > newMaxWeight {
						newMaxWeight = *st.WeightKg
					}
					if float64(st.Reps) > newMaxReps {
						newMaxReps = float64(st.Reps)
					}
					if st.WeightKg != nil && *st.WeightKg > 0 && st.Reps >= 1 && st.Reps <= 10 {
						val := *st.WeightKg * (1.0 + float64(st.Reps)/30.0)
						if val > newMax1RM {
							newMax1RM = val
						}
					}
				}
			}

			if newMaxWeight > priorMaxWeight && newMaxWeight > 0 {
				prRecords = append(prRecords, PRRecord{
					ExerciseName:  origName,
					PRType:        "max_weight",
					PreviousValue: priorMaxWeight,
					NewValue:      newMaxWeight,
				})
			}
			if newMax1RM > priorMax1RM && newMax1RM > 0 {
				prRecords = append(prRecords, PRRecord{
					ExerciseName:  origName,
					PRType:        "estimated_1rm",
					PreviousValue: priorMax1RM,
					NewValue:      newMax1RM,
				})
			}
			if newMaxReps > priorMaxReps && newMaxReps > 0 {
				prRecords = append(prRecords, PRRecord{
					ExerciseName:  origName,
					PRType:        "max_reps",
					PreviousValue: priorMaxReps,
					NewValue:      newMaxReps,
				})
			}
		}

		for _, set := range req.Sets {
			exName := strings.TrimSpace(set.ExerciseName)
			setID := uuid.New().String()
			catalogID, _ := resolveExercise(r.Context(), tx, exName, set.ExerciseID)
			setType := strings.TrimSpace(set.SetType)
			if setType == "" {
				setType = "normal"
			}
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO workout_session_sets (id, session_id, user_id, exercise_id, exercise_name, set_number, reps, weight_kg, duration_seconds, rpe, set_type)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
				setID, sessionID, userID, catalogID, exName, set.SetNumber, set.Reps, set.WeightKg, set.DurationSeconds, set.RPE, setType); err != nil {
				return fmt.Errorf("create set: %w", err)
			}
		}

		loaded, err := loadSessionDetail(r.Context(), tx, sessionID)
		if err != nil {
			return err
		}
		resp = loaded
		resp.NewPRs = prRecords

		// Award direct workout session XP + PR bonus (capped at 100 XP/day from workouts)
		loc := loadUserLocation(r.Context(), tx, userID)
		localTodayStart := questDateTimeInLocation(time.Now(), loc).UTC()
		var preXP int
		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&preXP); err != nil {
			return err
		}
		oldLevel, _, _ := levelFromXP(preXP)
		oldRank := hunterRankFromLevel(oldLevel)

		var todayWorkoutXP int
		_ = tx.QueryRow(r.Context(),
			`SELECT COALESCE(SUM(amount), 0) FROM xp_events
			 WHERE user_id = $1 AND source = 'workout' AND created_at >= $2`,
			userID, localTodayStart).Scan(&todayWorkoutXP)

		setBonus := len(req.Sets) * 3
		if setBonus > 40 {
			setBonus = 40
		}
		prBonus := len(prRecords) * 15
		if prBonus > 30 {
			prBonus = 30
		}
		xpAwarded := 20 + setBonus + prBonus
		const dailyWorkoutXPCap = 100
		if remaining := dailyWorkoutXPCap - todayWorkoutXP; remaining <= 0 {
			xpAwarded = 0
		} else if xpAwarded > remaining {
			xpAwarded = remaining
		}

		if xpAwarded > 0 {
			evID := uuid.New().String()
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO xp_events (id, user_id, amount, source, source_id) VALUES ($1,$2,$3,'workout',$4)`,
				evID, userID, xpAwarded, sessionID); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(),
				`UPDATE users SET xp = xp + $2, updated_at = now() WHERE id = $1`,
				userID, xpAwarded); err != nil {
				return err
			}
			if todayWorkoutXP == 0 {
				_, _ = ensureUserStats(r.Context(), tx, userID)
				_, _ = tx.Exec(r.Context(),
					`UPDATE user_stats SET str_stat = str_stat + 1, updated_at = now() WHERE user_id = $1`,
					userID)
			}
		}

		var postXP int
		if err := tx.QueryRow(r.Context(), `SELECT xp FROM users WHERE id = $1`, userID).Scan(&postXP); err != nil {
			return err
		}
		newLevel, xpInto, xpForNext := levelFromXP(postXP)
		resp.XPGained = xpAwarded
		resp.XP = postXP
		resp.Level = newLevel
		resp.XPIntoLevel = xpInto
		resp.XPForNextLevel = xpForNext
		resp.OldLevel = oldLevel
		resp.NewLevel = newLevel
		resp.OldRank = oldRank
		resp.NewRank = hunterRankFromLevel(newLevel)

		if req.SplitID != nil {
			spDetail, err := loadSplitDetail(r.Context(), tx, *req.SplitID)
			if err == nil {
				resp.NextDayID = spDetail.NextDayID
			}
		}
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "split or day not found")
		return
	}
	if errors.Is(err, errLabelRequired) {
		writeError(w, http.StatusBadRequest, errLabelRequired.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func loadSessionDetail(ctx context.Context, db dbExecutor, sessionID string) (sessionResponse, error) {
	var sr sessionResponse
	var sessionDate time.Time
	var notes *string
	var startedAt, endedAt *time.Time
	var bodyweightKg *float64
	var clientRequestID *string

	if err := db.QueryRow(ctx,
		`SELECT id, split_id, split_day_id, day_label, session_date, notes, started_at, ended_at, bodyweight_kg, client_request_id FROM workout_sessions WHERE id = $1`, sessionID).
		Scan(&sr.ID, &sr.SplitID, &sr.SplitDayID, &sr.DayLabel, &sessionDate, &notes, &startedAt, &endedAt, &bodyweightKg, &clientRequestID); err != nil {
		return sessionResponse{}, err
	}
	sr.SessionDate = sessionDate.Format("2006-01-02")
	if notes != nil {
		sr.Notes = *notes
	}
	sr.StartedAt = startedAt
	sr.EndedAt = endedAt
	sr.BodyweightKg = bodyweightKg
	sr.ClientRequestID = clientRequestID

	rows, err := db.Query(ctx,
		`SELECT id, exercise_id, exercise_name, set_number, reps, weight_kg, duration_seconds, rpe, set_type FROM workout_session_sets
		 WHERE session_id = $1 ORDER BY exercise_name, set_number`, sessionID)
	if err != nil {
		return sessionResponse{}, err
	}
	defer rows.Close()

	sr.Sets = []sessionSetResponse{}
	var totalVolume float64
	for rows.Next() {
		var set sessionSetResponse
		if err := rows.Scan(&set.ID, &set.ExerciseID, &set.ExerciseName, &set.SetNumber, &set.Reps, &set.WeightKg, &set.DurationSeconds, &set.RPE, &set.SetType); err != nil {
			return sessionResponse{}, err
		}
		if set.WeightKg != nil && *set.WeightKg > 0 {
			totalVolume += *set.WeightKg * float64(set.Reps)
		}
		sr.Sets = append(sr.Sets, set)
	}
	if err := rows.Err(); err != nil {
		return sessionResponse{}, err
	}
	sr.TotalVolume = totalVolume
	sr.TotalSets = len(sr.Sets)

	return sr, nil
}

func (s *Server) handleListWorkoutSessions(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	q := r.URL.Query()
	limit := parseIntOrDefault(q.Get("limit"), 25, 1, 200)
	offset := parseIntOrDefault(q.Get("offset"), 0, 0, 1_000_000)

	baseQuery := `FROM workout_sessions s`
	args := []any{userID}
	where := `WHERE s.user_id = $1`
	if exercise := q.Get("exercise"); exercise != "" {
		baseQuery += ` JOIN workout_session_sets ss ON ss.session_id = s.id`
		args = append(args, exercise)
		where += fmt.Sprintf(` AND (lower(ss.exercise_name) = lower($%d) OR ss.exercise_id = $%d)`, len(args), len(args))
	}
	if splitID := q.Get("splitID"); splitID != "" {
		args = append(args, splitID)
		where += fmt.Sprintf(` AND s.split_id = $%d`, len(args))
	}
	if dayID := q.Get("dayID"); dayID != "" {
		args = append(args, dayID)
		where += fmt.Sprintf(` AND s.split_day_id = $%d`, len(args))
	}

	var totalCount int
	countQuery := "SELECT COUNT(DISTINCT s.id) " + baseQuery + " " + where
	if err := s.pool.QueryRow(r.Context(), countQuery, args...).Scan(&totalCount); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to count sessions")
		return
	}

	if totalCount == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []sessionResponse{}, "total": 0})
		return
	}

	idQuery := fmt.Sprintf("SELECT s.id %s %s GROUP BY s.id, s.session_date, s.created_at ORDER BY s.session_date DESC, s.created_at DESC LIMIT %d OFFSET %d",
		baseQuery, where, limit, offset)
	idRows, err := s.pool.Query(r.Context(), idQuery, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to query session ids")
		return
	}
	defer idRows.Close()

	var sessionIDs []string
	for idRows.Next() {
		var id string
		if err := idRows.Scan(&id); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan session id")
			return
		}
		sessionIDs = append(sessionIDs, id)
	}
	idRows.Close()

	if len(sessionIDs) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []sessionResponse{}, "total": totalCount})
		return
	}

	// Batch load sessions in 1 query using WHERE id IN (...)
	inPlaceholders := make([]string, len(sessionIDs))
	sessionArgs := make([]any, len(sessionIDs))
	for i, id := range sessionIDs {
		inPlaceholders[i] = fmt.Sprintf("$%d", i+1)
		sessionArgs[i] = id
	}
	sessQuery := fmt.Sprintf(`SELECT id, split_id, split_day_id, day_label, session_date, notes, started_at, ended_at, bodyweight_kg, client_request_id
		FROM workout_sessions WHERE id IN (%s) ORDER BY session_date DESC, created_at DESC`, strings.Join(inPlaceholders, ","))

	sessRows, err := s.pool.Query(r.Context(), sessQuery, sessionArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to batch load sessions: "+err.Error())
		return
	}
	defer sessRows.Close()

	sessions := make([]sessionResponse, 0, len(sessionIDs))
	sessionMap := make(map[string]*sessionResponse)
	for sessRows.Next() {
		var sr sessionResponse
		var sessionDate time.Time
		var notes *string
		var startedAt, endedAt *time.Time
		var bodyweightKg *float64
		var clientRequestID *string
		if err := sessRows.Scan(&sr.ID, &sr.SplitID, &sr.SplitDayID, &sr.DayLabel, &sessionDate, &notes, &startedAt, &endedAt, &bodyweightKg, &clientRequestID); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan session: "+err.Error())
			return
		}
		sr.SessionDate = sessionDate.Format("2006-01-02")
		if notes != nil {
			sr.Notes = *notes
		}
		sr.StartedAt = startedAt
		sr.EndedAt = endedAt
		sr.BodyweightKg = bodyweightKg
		sr.ClientRequestID = clientRequestID
		sr.Sets = []sessionSetResponse{}
		sessions = append(sessions, sr)
	}
	sessRows.Close()

	for i := range sessions {
		sessionMap[sessions[i].ID] = &sessions[i]
	}

	// Batch load sets in 1 query using WHERE session_id IN (...)
	setQuery := fmt.Sprintf(`SELECT id, session_id, exercise_id, exercise_name, set_number, reps, weight_kg, duration_seconds, rpe, set_type
		FROM workout_session_sets WHERE session_id IN (%s) ORDER BY session_id, exercise_name, set_number`, strings.Join(inPlaceholders, ","))
	setRows, err := s.pool.Query(r.Context(), setQuery, sessionArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to batch load sets: "+err.Error())
		return
	}
	defer setRows.Close()

	for setRows.Next() {
		var set sessionSetResponse
		var sessID string
		if err := setRows.Scan(&set.ID, &sessID, &set.ExerciseID, &set.ExerciseName, &set.SetNumber, &set.Reps, &set.WeightKg, &set.DurationSeconds, &set.RPE, &set.SetType); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan set")
			return
		}
		if parent, ok := sessionMap[sessID]; ok {
			parent.Sets = append(parent.Sets, set)
			if set.WeightKg != nil && *set.WeightKg > 0 {
				parent.TotalVolume += *set.WeightKg * float64(set.Reps)
			}
			parent.TotalSets++
		}
	}
	setRows.Close()

	writeJSON(w, http.StatusOK, map[string]any{"entries": sessions, "total": totalCount})
}

func (s *Server) handleGetWorkoutSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	sessionID := r.PathValue("id")

	var owner string
	if err := s.pool.QueryRow(r.Context(), `SELECT user_id FROM workout_sessions WHERE id = $1`, sessionID).Scan(&owner); err != nil {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	if owner != userID {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}

	detail, err := loadSessionDetail(r.Context(), s.pool, sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load session")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleUpdateWorkoutSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	sessionID := r.PathValue("id")

	var req logSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := time.Parse("2006-01-02", req.SessionDate); err != nil {
		writeError(w, http.StatusBadRequest, "sessionDate must be YYYY-MM-DD")
		return
	}

	var resp sessionResponse
	err := withTx(r.Context(), s.pool, func(tx *Tx) error {
		var owner string
		if err := tx.QueryRow(r.Context(), `SELECT user_id FROM workout_sessions WHERE id = $1`, sessionID).Scan(&owner); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return errNotFound
			}
			return err
		}
		if owner != userID {
			return errNotFound
		}

		dayLabel := strings.TrimSpace(req.Label)
		if dayLabel == "" {
			return errLabelRequired
		}

		if _, err := tx.Exec(r.Context(),
			`UPDATE workout_sessions SET split_id=$2, split_day_id=$3, day_label=$4, session_date=$5, notes=$6
			 WHERE id = $1`,
			sessionID, req.SplitID, req.SplitDayID, dayLabel, req.SessionDate, nullableString(req.Notes)); err != nil {
			return err
		}

		if _, err := tx.Exec(r.Context(), `DELETE FROM workout_session_sets WHERE session_id = $1`, sessionID); err != nil {
			return err
		}
		for _, set := range req.Sets {
			exName := strings.TrimSpace(set.ExerciseName)
			if exName == "" || set.SetNumber < 1 || set.Reps < 0 {
				return fmt.Errorf("invalid set: exerciseName, setNumber (>=1) and reps (>=0) are required")
			}
			setID := uuid.New().String()
			catalogID, _ := resolveExercise(r.Context(), tx, exName, set.ExerciseID)
			setType := strings.TrimSpace(set.SetType)
			if setType == "" {
				setType = "normal"
			}
			if _, err := tx.Exec(r.Context(),
				`INSERT INTO workout_session_sets (id, session_id, user_id, exercise_id, exercise_name, set_number, reps, weight_kg, duration_seconds, rpe, set_type)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
				setID, sessionID, userID, catalogID, exName, set.SetNumber, set.Reps, set.WeightKg, set.DurationSeconds, set.RPE, setType); err != nil {
				return err
			}
		}

		loaded, err := loadSessionDetail(r.Context(), tx, sessionID)
		if err != nil {
			return err
		}
		resp = loaded
		return nil
	})
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	if errors.Is(err, errLabelRequired) {
		writeError(w, http.StatusBadRequest, errLabelRequired.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update session")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteWorkoutSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	sessionID := r.PathValue("id")

	tag, err := s.pool.Exec(r.Context(), `DELETE FROM workout_sessions WHERE id = $1 AND user_id = $2`, sessionID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete session")
		return
	}
	if rowsAffected(tag) == 0 {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (s *Server) handleListExerciseNames(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	rows, err := s.pool.Query(r.Context(),
		`SELECT DISTINCT exercise_name FROM workout_session_sets
		 WHERE user_id = $1 ORDER BY lower(exercise_name)`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load exercise names")
		return
	}
	defer rows.Close()

	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load exercise names")
			return
		}
		names = append(names, name)
	}
	writeJSON(w, http.StatusOK, names)
}

func (s *Server) handleGetExerciseHistory(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	name := r.PathValue("name")

	rows, err := s.pool.Query(r.Context(), `
		SELECT ss.reps, ss.weight_kg, ss.duration_seconds, ss.rpe, ss.set_type, ws.session_date
		FROM workout_session_sets ss
		JOIN workout_sessions ws ON ws.id = ss.session_id
		LEFT JOIN exercises e ON e.id = ss.exercise_id
		WHERE ss.user_id = $1 AND (
			ss.exercise_id = $2
			OR lower(ss.exercise_name) = lower($2)
			OR (e.id IS NOT NULL AND (lower(e.name) = lower($2) OR lower(e.slug) = lower($2)))
		)
		ORDER BY ws.session_date DESC, ss.created_at DESC`, userID, name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load exercise history: "+err.Error())
		return
	}
	defer rows.Close()

	type historySet struct {
		Reps            int      `json:"reps"`
		WeightKg        *float64 `json:"weight_kg"`
		DurationSeconds *int     `json:"duration_seconds,omitempty"`
		RPE             *float64 `json:"rpe,omitempty"`
		SetType         string   `json:"set_type"`
		Estimated1RM    *float64 `json:"estimated_1rm,omitempty"`
		Date            string   `json:"date"`
	}
	sets := []historySet{}
	var best *historySet
	for rows.Next() {
		var hs historySet
		var date time.Time
		if err := rows.Scan(&hs.Reps, &hs.WeightKg, &hs.DurationSeconds, &hs.RPE, &hs.SetType, &date); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load exercise history")
			return
		}
		hs.Date = date.Format("2006-01-02")
		if hs.WeightKg != nil && *hs.WeightKg > 0 && hs.Reps >= 1 && hs.Reps <= 10 {
			e1rm := *hs.WeightKg * (1.0 + float64(hs.Reps)/30.0)
			hs.Estimated1RM = &e1rm
		}
		sets = append(sets, hs)
		if hs.WeightKg != nil && (best == nil || best.WeightKg == nil || *hs.WeightKg > *best.WeightKg) {
			b := hs
			best = &b
		}
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load exercise history")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"sets": sets, "best": best})
}
