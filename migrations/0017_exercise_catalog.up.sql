CREATE TABLE exercises (
    id varchar(36) PRIMARY KEY,
    slug varchar(191) UNIQUE NOT NULL,
    name varchar(191) NOT NULL,
    aliases json NOT NULL,
    muscle_group varchar(50) NOT NULL,
    secondary_groups json NOT NULL,
    equipment varchar(50) NOT NULL,
    category varchar(50) NOT NULL,
    is_bodyweight boolean NOT NULL DEFAULT false,
    is_timed boolean NOT NULL DEFAULT false,
    stat_type varchar(10) NOT NULL DEFAULT 'STR',
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY exercises_category_idx (category),
    KEY exercises_muscle_group_idx (muscle_group),
    KEY exercises_name_idx (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Seed 85+ canonical exercises
INSERT INTO exercises (id, slug, name, aliases, muscle_group, secondary_groups, equipment, category, is_bodyweight, is_timed, stat_type) VALUES
-- Chest (Strength)
('ex-bench-press', 'bench-press', 'Bench Press', '["Barbell Bench Press", "Flat Bench Press", "Flat Barbell Bench Press"]', 'chest', '["triceps", "shoulders"]', 'barbell', 'strength', false, false, 'STR'),
('ex-incline-db-press', 'incline-dumbbell-press', 'Incline Dumbbell Press', '["Incline DB Press", "Incline Dumbbell Bench Press"]', 'chest', '["shoulders", "triceps"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-incline-bb-press', 'incline-barbell-press', 'Incline Barbell Press', '["Incline Bench Press", "Incline Barbell Bench"]', 'chest', '["shoulders", "triceps"]', 'barbell', 'strength', false, false, 'STR'),
('ex-flat-db-fly', 'flat-dumbbell-fly', 'Flat Dumbbell Fly', '["Dumbbell Fly", "DB Fly", "Flat DB Fly"]', 'chest', '["shoulders"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-cable-fly', 'cable-fly', 'Cable Fly', '["Cable Crossover", "Standing Cable Fly"]', 'chest', '["shoulders"]', 'cable', 'strength', false, false, 'STR'),
('ex-close-grip-bench', 'close-grip-bench-press', 'Close-Grip Bench Press', '["Close Grip Bench", "CGBP"]', 'chest', '["triceps", "shoulders"]', 'barbell', 'strength', false, false, 'STR'),
('ex-decline-bench-press', 'decline-bench-press', 'Decline Bench Press', '["Decline Barbell Bench Press"]', 'chest', '["triceps"]', 'barbell', 'strength', false, false, 'STR'),
('ex-dumbbell-pullover', 'dumbbell-pullover', 'Pullover', '["Dumbbell Pullover", "DB Pullover"]', 'chest', '["lats", "triceps"]', 'dumbbell', 'strength', false, false, 'STR'),

-- Shoulders (Strength)
('ex-overhead-press', 'overhead-press', 'Overhead Press', '["OHP", "Standing Overhead Press", "Military Press", "Barbell Shoulder Press"]', 'shoulders', '["triceps", "core"]', 'barbell', 'strength', false, false, 'STR'),
('ex-lateral-raise', 'lateral-raise', 'Lateral Raise', '["Side Lateral Raise", "Dumbbell Lateral Raise", "DB Lateral Raise"]', 'shoulders', '[]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-cable-lateral-raise', 'cable-lateral-raise', 'Cable Lateral Raise', '["Single Arm Cable Lateral Raise"]', 'shoulders', '[]', 'cable', 'strength', false, false, 'STR'),
('ex-seated-db-press', 'seated-dumbbell-shoulder-press', 'Seated Dumbbell Shoulder Press', '["Seated DB Shoulder Press", "Dumbbell Shoulder Press"]', 'shoulders', '["triceps"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-seated-bb-press', 'seated-barbell-press', 'Seated Barbell Press', '["Seated Overhead Press", "Seated Military Press"]', 'shoulders', '["triceps"]', 'barbell', 'strength', false, false, 'STR'),
('ex-arnold-press', 'arnold-press', 'Arnold Press', '["Dumbbell Arnold Press"]', 'shoulders', '["triceps"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-rear-delt-fly', 'rear-delt-fly', 'Rear Delt Fly', '["Dumbbell Rear Delt Fly", "Reverse Fly", "Bent-Over Rear Delt Fly"]', 'shoulders', '["upper_back"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-front-raise', 'front-raise', 'Front Raise', '["Dumbbell Front Raise", "DB Front Raise"]', 'shoulders', '[]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-face-pull', 'face-pull', 'Face Pull', '["Cable Face Pull", "Rope Face Pull"]', 'shoulders', '["rear_delts", "upper_back"]', 'cable', 'strength', false, false, 'STR'),
('ex-barbell-shrug', 'barbell-shrug', 'Barbell Shrug', '["Shrugs", "BB Shrug"]', 'shoulders', '["traps"]', 'barbell', 'strength', false, false, 'STR'),

-- Back (Strength)
('ex-deadlift', 'deadlift', 'Deadlift', '["Conventional Deadlift", "Barbell Deadlift"]', 'back', '["glutes", "hamstrings", "core", "traps"]', 'barbell', 'strength', false, false, 'STR'),
('ex-barbell-row', 'barbell-row', 'Barbell Row', '["Bent-Over Barbell Row", "Bent Over Row", "BB Row"]', 'back', '["biceps", "rear_delts"]', 'barbell', 'strength', false, false, 'STR'),
('ex-pendlay-row', 'pendlay-row', 'Pendlay Row', '["Strict Barbell Row"]', 'back', '["biceps", "core"]', 'barbell', 'strength', false, false, 'STR'),
('ex-seated-cable-row', 'seated-cable-row', 'Seated Cable Row', '["Cable Row", "Low Cable Row"]', 'back', '["biceps", "rear_delts"]', 'cable', 'strength', false, false, 'STR'),
('ex-lat-pulldown', 'lat-pulldown', 'Lat Pulldown', '["Cable Lat Pulldown", "Wide Lat Pulldown"]', 'back', '["biceps"]', 'cable', 'strength', false, false, 'STR'),
('ex-tbar-row', 'tbar-row', 'T-Bar Row', '["T-Bar Rows", "Chest Supported T-Bar Row"]', 'back', '["biceps", "traps"]', 'machine', 'strength', false, false, 'STR'),
('ex-straight-arm-pulldown', 'straight-arm-pulldown', 'Straight-Arm Pulldown', '["Straight Arm Cable Pulldown"]', 'back', '["triceps"]', 'cable', 'strength', false, false, 'STR'),
('ex-dumbbell-row', 'dumbbell-row', 'Dumbbell Row', '["Single Arm DB Row", "One Arm Dumbbell Row"]', 'back', '["biceps"]', 'dumbbell', 'strength', false, false, 'STR'),

-- Arms (Strength)
('ex-barbell-curl', 'barbell-curl', 'Barbell Curl', '["Standing Barbell Curl", "BB Curl"]', 'arms', '["forearms"]', 'barbell', 'strength', false, false, 'STR'),
('ex-ezbar-curl', 'ez-bar-curl', 'EZ-Bar Curl', '["EZ Curl", "Standing EZ-Bar Curl"]', 'arms', '["forearms"]', 'barbell', 'strength', false, false, 'STR'),
('ex-dumbbell-curl', 'dumbbell-curl', 'Dumbbell Curl', '["Standing Dumbbell Curl", "DB Curl", "Bicep Curl"]', 'arms', '["forearms"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-hammer-curl', 'hammer-curl', 'Hammer Curl', '["DB Hammer Curl", "Neutral Grip Curl"]', 'arms', '["brachialis", "forearms"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-preacher-curl', 'preacher-curl', 'Preacher Curl', '["EZ-Bar Preacher Curl", "DB Preacher Curl"]', 'arms', '[]', 'barbell', 'strength', false, false, 'STR'),
('ex-cable-curl', 'cable-curl', 'Cable Curl', '["Bicep Cable Curl"]', 'arms', '[]', 'cable', 'strength', false, false, 'STR'),
('ex-skull-crushers', 'skull-crushers', 'Skull Crushers', '["Lying Triceps Extension", "EZ-Bar Skull Crusher"]', 'arms', '["triceps"]', 'barbell', 'strength', false, false, 'STR'),
('ex-triceps-pushdown', 'triceps-pushdown', 'Triceps Pushdown', '["Cable Triceps Pushdown", "Tricep Pushdown"]', 'arms', '[]', 'cable', 'strength', false, false, 'STR'),
('ex-triceps-rope-pushdown', 'triceps-rope-pushdown', 'Triceps Rope Pushdown', '["Rope Pushdown"]', 'arms', '[]', 'cable', 'strength', false, false, 'STR'),
('ex-overhead-triceps-ext', 'overhead-triceps-extension', 'Overhead Triceps Extension', '["DB Overhead Tricep Extension", "Cable Overhead Triceps Ext"]', 'arms', '[]', 'dumbbell', 'strength', false, false, 'STR'),

-- Legs (Strength)
('ex-back-squat', 'back-squat', 'Back Squat', '["Squat", "Barbell Back Squat", "Barbell Squat"]', 'legs', '["glutes", "hamstrings", "core"]', 'barbell', 'strength', false, false, 'STR'),
('ex-front-squat', 'front-squat', 'Front Squat', '["Barbell Front Squat"]', 'legs', '["quads", "core"]', 'barbell', 'strength', false, false, 'STR'),
('ex-romanian-deadlift', 'romanian-deadlift', 'Romanian Deadlift', '["RDL", "Barbell RDL", "Dumbbell RDL"]', 'legs', '["hamstrings", "glutes", "lower_back"]', 'barbell', 'strength', false, false, 'STR'),
('ex-leg-press', 'leg-press', 'Leg Press', '["45 Degree Leg Press", "Machine Leg Press"]', 'legs', '["quads", "glutes"]', 'machine', 'strength', false, false, 'STR'),
('ex-leg-extension', 'leg-extension', 'Leg Extension', '["Quad Extension", "Machine Leg Extension"]', 'legs', '["quads"]', 'machine', 'strength', false, false, 'STR'),
('ex-leg-curl', 'leg-curl', 'Leg Curl', '["Lying Leg Curl", "Hamstring Curl"]', 'legs', '["hamstrings"]', 'machine', 'strength', false, false, 'STR'),
('ex-seated-leg-curl', 'seated-leg-curl', 'Seated Leg Curl', '["Machine Seated Leg Curl"]', 'legs', '["hamstrings"]', 'machine', 'strength', false, false, 'STR'),
('ex-standing-calf-raise', 'standing-calf-raise', 'Standing Calf Raise', '["Calf Raise", "Barbell Calf Raise"]', 'legs', '["calves"]', 'machine', 'strength', false, false, 'STR'),
('ex-seated-calf-raise', 'seated-calf-raise', 'Seated Calf Raise', '["Machine Seated Calf Raise"]', 'legs', '["calves"]', 'machine', 'strength', false, false, 'STR'),
('ex-walking-lunges', 'walking-lunges', 'Walking Lunges', '["Lunges", "DB Walking Lunges"]', 'legs', '["quads", "glutes"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-dumbbell-lunges', 'dumbbell-lunges', 'Dumbbell Lunges', '["DB Lunges", "Stationary Lunges"]', 'legs', '["quads", "glutes"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-bulgarian-split-squat', 'bulgarian-split-squat', 'Bulgarian Split Squats', '["Rear Foot Elevated Split Squat", "BSS"]', 'legs', '["quads", "glutes"]', 'dumbbell', 'strength', false, false, 'STR'),
('ex-goblet-squat', 'goblet-squat', 'Goblet Squat', '["Dumbbell Goblet Squat", "KB Goblet Squat"]', 'legs', '["quads", "core"]', 'dumbbell', 'strength', false, false, 'STR'),

-- Calisthenics: Push
('ex-push-ups', 'push-ups', 'Push-Ups', '["Push-up", "Pushups", "Standard Push-Up", "Floor Push-Ups"]', 'chest', '["triceps", "shoulders", "core"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-diamond-push-ups', 'diamond-push-ups', 'Diamond Push-Ups', '["Triangle Push-Ups", "Close Grip Push-Ups"]', 'arms', '["triceps", "chest"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-pike-push-ups', 'pike-push-ups', 'Pike Push-Ups', '["Pike Press", "Elevated Pike Push-Ups"]', 'shoulders', '["triceps", "upper_chest"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-archer-push-ups', 'archer-push-ups', 'Archer Push-Ups', '["Side-to-Side Push-Ups"]', 'chest', '["triceps", "shoulders"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-decline-push-ups', 'decline-push-ups', 'Decline Push-Ups', '["Feet Elevated Push-Ups"]', 'chest', '["upper_chest", "shoulders"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-pseudo-planche-pu', 'pseudo-planche-push-ups', 'Pseudo Planche Push-Ups', '["PPPU", "Planche Lean Push-Ups"]', 'shoulders', '["chest", "core"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-handstand-push-ups', 'handstand-push-ups', 'Handstand Push-Ups', '["HSPU", "Wall Handstand Push-Ups"]', 'shoulders', '["triceps", "traps"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-dips', 'dips', 'Dips', '["Parallel Bar Dips", "Tricep Dips", "Chest Dips"]', 'chest', '["triceps", "shoulders"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-ring-dips', 'ring-dips', 'Ring Dips', '["Gymnastic Ring Dips"]', 'chest', '["triceps", "stabilizers"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-straight-bar-dips', 'straight-bar-dips', 'Straight Bar Dips', '["Bar Dips"]', 'chest', '["triceps"]', 'bodyweight', 'calisthenics', true, false, 'STR'),

-- Calisthenics: Pull
('ex-pull-ups', 'pull-ups', 'Pull-Ups', '["Pull-up", "Pullups", "Overhand Pull-Ups"]', 'back', '["biceps", "forearms"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-chin-ups', 'chin-ups', 'Chin-Ups', '["Underhand Pull-Ups", "Chin-up"]', 'arms', '["biceps", "lats"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-weighted-pull-ups', 'weighted-pull-ups', 'Weighted Pull-Ups', '["Weighted Pullups"]', 'back', '["biceps"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-wide-grip-pull-ups', 'wide-grip-pull-ups', 'Wide-Grip Pull-Ups', '["Wide Pull-Ups"]', 'back', '["lats"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-muscle-ups', 'muscle-ups', 'Muscle-Ups', '["Bar Muscle-Up", "Ring Muscle-Up"]', 'back', '["chest", "triceps", "shoulders"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-inverted-rows', 'inverted-rows', 'Inverted Rows', '["Australian Pull-Ups", "Horizontal Pull-Ups", "Body Rows"]', 'back', '["biceps", "rear_delts"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-archer-pull-ups', 'archer-pull-ups', 'Archer Pull-Ups', '["Side Pull-Ups"]', 'back', '["biceps"]', 'bodyweight', 'calisthenics', true, false, 'STR'),

-- Calisthenics: Legs & Bodyweight Lower
('ex-bodyweight-squats', 'bodyweight-squats', 'Bodyweight Squats', '["Air Squats", "Free Squats"]', 'legs', '["quads", "glutes"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-pistol-squats', 'pistol-squats', 'Pistol Squats', '["Single Leg Squat", "One-Legged Squats"]', 'legs', '["quads", "glutes", "balance"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-shrimp-squats', 'shrimp-squats', 'Shrimp Squats', '["Airborne Lunges"]', 'legs', '["quads", "glutes"]', 'bodyweight', 'calisthenics', true, false, 'STR'),
('ex-jump-squats', 'jump-squats', 'Jump Squats', '["Squat Jumps", "Explosive Squats"]', 'legs', '["calves", "quads"]', 'bodyweight', 'calisthenics', true, false, 'AGI'),

-- Calisthenics / Isometric Skills (Timed & Holds)
('ex-plank', 'plank', 'Plank', '["Forearm Plank", "Abdominal Plank"]', 'core', '["shoulders"]', 'bodyweight', 'calisthenics', true, true, 'VIT'),
('ex-side-plank', 'side-plank', 'Side Plank', '["Oblique Plank"]', 'core', '["obliques"]', 'bodyweight', 'calisthenics', true, true, 'VIT'),
('ex-hollow-hold', 'hollow-hold', 'Hollow Hold', '["Hollow Body Hold", "Hollow Rock"]', 'core', '["hip_flexors"]', 'bodyweight', 'calisthenics', true, true, 'VIT'),
('ex-lsit', 'l-sit', 'L-Sit', '["L Sit Hold", "Parallel Bar L-Sit"]', 'core', '["hip_flexors", "triceps", "shoulders"]', 'bodyweight', 'calisthenics', true, true, 'STR'),
('ex-vsit', 'v-sit', 'V-Sit', '["Advanced L-Sit"]', 'core', '["abs", "hip_flexors"]', 'bodyweight', 'calisthenics', true, true, 'STR'),
('ex-handstand-hold', 'handstand-hold', 'Handstand Hold', '["Wall Handstand", "Freestanding Handstand"]', 'shoulders', '["core", "wrist_flexors"]', 'bodyweight', 'calisthenics', true, true, 'AGI'),
('ex-planche-lean', 'planche-lean', 'Planche Lean', '["Straight Arm Planche Lean"]', 'shoulders', '["wrists", "core"]', 'bodyweight', 'calisthenics', true, true, 'STR'),
('ex-tuck-planche', 'tuck-planche', 'Tuck Planche', '["Tuck Planche Hold"]', 'shoulders', '["chest", "core"]', 'bodyweight', 'calisthenics', true, true, 'STR'),
('ex-front-lever-hold', 'front-lever-hold', 'Front Lever Hold', '["Tuck Front Lever", "Front Lever"]', 'back', '["lats", "core"]', 'bodyweight', 'calisthenics', true, true, 'STR'),
('ex-back-lever-hold', 'back-lever-hold', 'Back Lever Hold', '["Back Lever"]', 'shoulders', '["biceps", "lower_back"]', 'bodyweight', 'calisthenics', true, true, 'STR'),

-- Core
('ex-hanging-leg-raise', 'hanging-leg-raise', 'Hanging Leg Raise', '["HLR", "Bar Hanging Leg Raise"]', 'core', '["grip", "hip_flexors"]', 'bodyweight', 'core', true, false, 'STR'),
('ex-hanging-knee-raise', 'hanging-knee-raise', 'Hanging Knee Raise', '["Captains Chair Knee Raise", "HKR"]', 'core', '["hip_flexors"]', 'bodyweight', 'core', true, false, 'STR'),
('ex-toes-to-bar', 'toes-to-bar', 'Toes-to-Bar', '["T2B", "Toes to Bar"]', 'core', '["lats", "grip"]', 'bodyweight', 'core', true, false, 'STR'),
('ex-cable-crunch', 'cable-crunch', 'Cable Crunch', '["Kneeling Cable Crunch", "Rope Cable Crunch"]', 'core', '[]', 'cable', 'core', false, false, 'STR'),
('ex-dragon-flag', 'dragon-flag', 'Dragon Flag', '["Bruce Lee Dragon Flag"]', 'core', '["hip_flexors", "lats"]', 'bodyweight', 'core', true, false, 'STR'),
('ex-ab-wheel-rollout', 'ab-wheel-rollout', 'Ab Wheel Rollout', '["Ab Roller"]', 'core', '["shoulders", "lats"]', 'other', 'core', true, false, 'STR'),
('ex-russian-twist', 'russian-twist', 'Russian Twist', '["DB Russian Twist", "Bodyweight Russian Twist"]', 'core', '["obliques"]', 'bodyweight', 'core', true, false, 'STR'),

-- Cardio / Conditioning
('ex-burpees', 'burpees', 'Burpees', '["Full Burpee", "Chest-to-Floor Burpee"]', 'full_body', '["legs", "chest", "core"]', 'bodyweight', 'cardio', true, false, 'END'),
('ex-mountain-climbers', 'mountain-climbers', 'Mountain Climbers', '["Running Planks"]', 'core', '["shoulders", "legs"]', 'bodyweight', 'cardio', true, false, 'AGI'),
('ex-jump-rope', 'jump-rope', 'Jump Rope', '["Skipping Rope", "Double Unders"]', 'legs', '["calves", "shoulders"]', 'other', 'cardio', false, true, 'AGI'),
('ex-running', 'run-km', 'Run KM', '["Running", "Treadmill Run", "Jogging"]', 'legs', '["cardio", "stamina"]', 'other', 'cardio', false, true, 'END'),
('ex-cycling', 'cycling', 'Cycling', '["Stationary Bike", "Spin Bike"]', 'legs', '["cardio"]', 'machine', 'cardio', false, true, 'END'),
('ex-rowing', 'rowing', 'Rowing', '["Concept2 Rower", "Row Machine"]', 'full_body', '["back", "legs", "cardio"]', 'machine', 'cardio', false, true, 'END');
