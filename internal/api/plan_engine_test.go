package api

import (
	"reflect"
	"testing"
)

func TestGeneratePlanDeterministicTable(t *testing.T) {
	profiles := []struct {
		name           string
		profile        UserProfileResponse
		wantStarter    bool
		wantSplitType  string
		forbiddenNames []string
	}{
		// 1-6: Equipment x Goal (bodyweight)
		{"none_muscle_3d", UserProfileResponse{PrimaryGoal: "muscle", Experience: "none", Equipment: "none", TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 30}, false, "full_body", []string{"Bench Press", "Back Squat", "Deadlift", "Lat Pulldown"}},
		{"none_strength_4d", UserProfileResponse{PrimaryGoal: "strength", Experience: "under6m", Equipment: "none", TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 45}, false, "upper_lower", []string{"Bench Press", "Barbell Row"}},
		{"none_fatloss_3d", UserProfileResponse{PrimaryGoal: "fat_loss", Experience: "none", Equipment: "none", TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 30}, false, "full_body", []string{"Cycling", "Rowing"}},
		{"none_skills_5d", UserProfileResponse{PrimaryGoal: "skills", Experience: "m6to24", Equipment: "none", TrainingWeekdays: []int{1, 2, 3, 5, 6}, SessionMinutes: 45}, false, "ppl_upper_lower", []string{"Cable Fly"}},
		{"none_endurance_2d", UserProfileResponse{PrimaryGoal: "endurance", Experience: "none", Equipment: "none", TrainingWeekdays: []int{2, 5}, SessionMinutes: 20}, false, "full_body", []string{"Leg Press"}},
		{"none_general_6d", UserProfileResponse{PrimaryGoal: "general", Experience: "over2y", Equipment: "none", TrainingWeekdays: []int{1, 2, 3, 4, 5, 6}, SessionMinutes: 60}, false, "ppl", []string{"Deadlift"}},

		// 7-12: Home basic (dumbbell + bodyweight)
		{"home_muscle_4d", UserProfileResponse{PrimaryGoal: "muscle", Experience: "under6m", Equipment: "home_basic", TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 45}, false, "upper_lower", []string{"Bench Press", "Lat Pulldown", "Leg Press"}},
		{"home_strength_3d", UserProfileResponse{PrimaryGoal: "strength", Experience: "m6to24", Equipment: "home_basic", TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 45}, false, "full_body", []string{"Deadlift", "Cable Fly"}},
		{"home_fatloss_4d", UserProfileResponse{PrimaryGoal: "fat_loss", Experience: "m6to24", Equipment: "home_basic", TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 30}, false, "upper_lower", []string{"Back Squat"}},
		{"home_skills_3d", UserProfileResponse{PrimaryGoal: "skills", Experience: "over2y", Equipment: "home_basic", TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 45}, false, "full_body", []string{"Seated Cable Row"}},
		{"home_endurance_5d", UserProfileResponse{PrimaryGoal: "endurance", Experience: "under6m", Equipment: "home_basic", TrainingWeekdays: []int{1, 2, 3, 4, 5}, SessionMinutes: 30}, false, "ppl_upper_lower", []string{"Barbell Row"}},
		{"home_general_2d", UserProfileResponse{PrimaryGoal: "general", Experience: "none", Equipment: "home_basic", TrainingWeekdays: []int{1, 4}, SessionMinutes: 20}, false, "full_body", []string{"Leg Curl"}},

		// 13-18: Gym (full equipment)
		{"gym_muscle_6d", UserProfileResponse{PrimaryGoal: "muscle", Experience: "m6to24", Equipment: "gym", TrainingWeekdays: []int{1, 2, 3, 4, 5, 6}, SessionMinutes: 60}, false, "ppl", nil},
		{"gym_strength_4d", UserProfileResponse{PrimaryGoal: "strength", Experience: "over2y", Equipment: "gym", TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 60}, false, "upper_lower", nil},
		{"gym_fatloss_5d", UserProfileResponse{PrimaryGoal: "fat_loss", Experience: "under6m", Equipment: "gym", TrainingWeekdays: []int{1, 2, 3, 5, 6}, SessionMinutes: 45}, false, "ppl_upper_lower", nil},
		{"gym_endurance_3d", UserProfileResponse{PrimaryGoal: "endurance", Experience: "m6to24", Equipment: "gym", TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 45}, false, "full_body", nil},
		{"gym_skills_4d", UserProfileResponse{PrimaryGoal: "skills", Experience: "over2y", Equipment: "gym", TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 45}, false, "upper_lower", nil},
		{"gym_general_3d", UserProfileResponse{PrimaryGoal: "general", Experience: "none", Equipment: "gym", TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 30}, false, "full_body", nil},

		// 19-23: Limitations filtering
		{"lim_knee_gym", UserProfileResponse{PrimaryGoal: "muscle", Experience: "m6to24", Equipment: "gym", Limitations: []string{"knee"}, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 45}, false, "full_body", []string{"Back Squat", "Walking Lunges", "Jump Squats", "Pistol Squats", "Mountain Climbers"}},
		{"lim_shoulder_gym", UserProfileResponse{PrimaryGoal: "muscle", Experience: "m6to24", Equipment: "gym", Limitations: []string{"shoulder"}, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 45}, false, "full_body", []string{"Overhead Press", "Seated Dumbbell Shoulder Press", "Dips", "Pike Push-Ups"}},
		{"lim_lower_back_gym", UserProfileResponse{PrimaryGoal: "strength", Experience: "over2y", Equipment: "gym", Limitations: []string{"lower_back"}, TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 45}, false, "upper_lower", []string{"Deadlift", "Romanian Deadlift", "Barbell Row"}},
		{"lim_wrist_none", UserProfileResponse{PrimaryGoal: "muscle", Experience: "none", Equipment: "none", Limitations: []string{"wrist_elbow"}, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 30}, false, "full_body", []string{"Push-Ups", "Diamond Push-Ups", "Pike Push-Ups", "L-Sit"}},
		{"lim_ankle_hip_home", UserProfileResponse{PrimaryGoal: "fat_loss", Experience: "under6m", Equipment: "home_basic", Limitations: []string{"ankle_hip"}, TrainingWeekdays: []int{1, 2, 4, 5}, SessionMinutes: 30}, false, "upper_lower", []string{"Jump Squats", "Walking Lunges", "Mountain Climbers"}},

		// 24-27: Red flags, Clearance, Under-18
		{"redflag_heart_bp", UserProfileResponse{PrimaryGoal: "strength", Experience: "over2y", Equipment: "gym", HealthFlags: []string{"heart_bp"}, ClearanceAck: false, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 60}, true, "starter", []string{"Bench Press", "Deadlift", "Back Squat"}},
		{"redflag_cleared", UserProfileResponse{PrimaryGoal: "strength", Experience: "over2y", Equipment: "gym", HealthFlags: []string{"heart_bp"}, ClearanceAck: true, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 45}, false, "full_body", nil},
		{"redflag_pregnancy", UserProfileResponse{PrimaryGoal: "fat_loss", Experience: "m6to24", Equipment: "home_basic", HealthFlags: []string{"pregnancy_postpartum"}, ClearanceAck: false, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 30}, true, "starter", []string{"Deadlift"}},
		{"under18_fatloss_blocked", UserProfileResponse{PrimaryGoal: "fat_loss", Experience: "under6m", Equipment: "home_basic", IsUnder18: true, TrainingWeekdays: []int{1, 3, 5}, SessionMinutes: 30}, false, "full_body", nil},
	}

	if len(profiles) < 25 {
		t.Fatalf("expected at least 25 test profiles, got %d", len(profiles))
	}

	for _, tc := range profiles {
		t.Run(tc.name, func(t *testing.T) {
			plan1 := GeneratePlan(tc.profile, canonicalPlanCatalog)
			plan2 := GeneratePlan(tc.profile, canonicalPlanCatalog)

			if !reflect.DeepEqual(plan1, plan2) {
				t.Fatalf("expected deterministic plan output")
			}
			if plan1.IsStarterPlan != tc.wantStarter {
				t.Errorf("IsStarterPlan: got %v, want %v", plan1.IsStarterPlan, tc.wantStarter)
			}
			if plan1.SplitType != tc.wantSplitType {
				t.Errorf("SplitType: got %q, want %q", plan1.SplitType, tc.wantSplitType)
			}
			if len(plan1.Days) != 7 {
				t.Errorf("expected 7 days (including rest days), got %d", len(plan1.Days))
			}

			maxExercises := tc.profile.SessionMinutes / 7
			if maxExercises < 2 {
				maxExercises = 2
			}
			if maxExercises > 6 {
				maxExercises = 6
			}

			forbidden := make(map[string]bool, len(tc.forbiddenNames))
			for _, f := range tc.forbiddenNames {
				forbidden[f] = true
			}

			for _, d := range plan1.Days {
				if d.IsRest {
					if len(d.Exercises) != 0 {
						t.Errorf("rest day %d should have 0 exercises", d.Weekday)
					}
					continue
				}
				if len(d.Exercises) == 0 {
					t.Errorf("training day %d (%s) has 0 exercises", d.Weekday, d.Name)
				}
				if !plan1.IsStarterPlan && len(d.Exercises) > maxExercises {
					t.Errorf("training day %d has %d exercises, exceeds time budget max %d", d.Weekday, len(d.Exercises), maxExercises)
				}
				for _, ex := range d.Exercises {
					if forbidden[ex.ExerciseName] {
						t.Errorf("day %d included forbidden exercise %q", d.Weekday, ex.ExerciseName)
					}
					if tc.profile.IsUnder18 && ex.TargetSets > 3 {
						t.Errorf("under-18 profile got %d sets (max 3 allowed)", ex.TargetSets)
					}
				}
			}
		})
	}
}
