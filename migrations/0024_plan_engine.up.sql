ALTER TABLE exercises ADD COLUMN tags json NULL;

UPDATE exercises SET tags = '["knee_unfriendly", "impact"]' WHERE id IN ('ex-jump-squats', 'ex-burpees', 'ex-jump-rope', 'ex-running');
UPDATE exercises SET tags = '["knee_unfriendly"]' WHERE id IN ('ex-walking-lunges', 'ex-dumbbell-lunges', 'ex-bulgarian-split-squat', 'ex-pistol-squats', 'ex-shrimp-squats', 'ex-back-squat', 'ex-front-squat');
UPDATE exercises SET tags = '["back_loaded"]' WHERE id IN ('ex-deadlift', 'ex-romanian-deadlift', 'ex-barbell-row', 'ex-pendlay-row');
UPDATE exercises SET tags = '["overhead", "shoulder_loaded"]' WHERE id IN ('ex-overhead-press', 'ex-seated-db-press', 'ex-seated-bb-press', 'ex-arnold-press', 'ex-dips', 'ex-ring-dips', 'ex-straight-bar-dips', 'ex-overhead-triceps-ext');
UPDATE exercises SET tags = '["overhead", "wrist_loaded"]' WHERE id IN ('ex-handstand-push-ups', 'ex-handstand-hold', 'ex-pike-push-ups');
UPDATE exercises SET tags = '["wrist_loaded"]' WHERE id IN ('ex-planche-lean', 'ex-tuck-planche', 'ex-pseudo-planche-pu', 'ex-push-ups', 'ex-diamond-push-ups', 'ex-archer-push-ups', 'ex-decline-push-ups', 'ex-lsit', 'ex-vsit');

ALTER TABLE workout_splits ADD COLUMN is_generated boolean NOT NULL DEFAULT 0;
ALTER TABLE workout_splits ADD COLUMN profile_version varchar(64) NULL;
ALTER TABLE workout_splits ADD COLUMN last_regenerated_at datetime(6) NULL;

ALTER TABLE workout_split_days ADD COLUMN weekday int NULL;

ALTER TABLE quests ADD COLUMN kind varchar(20) NOT NULL DEFAULT 'program';
ALTER TABLE quests ADD COLUMN split_day_id varchar(36) NULL;

ALTER TABLE quest_items ADD COLUMN exercise_name varchar(191) NULL;
ALTER TABLE quest_items ADD COLUMN exercise_id varchar(36) NULL;
