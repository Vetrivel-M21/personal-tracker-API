-- 1. workout_split_days: add is_rest
ALTER TABLE workout_split_days ADD COLUMN is_rest boolean NOT NULL DEFAULT false;

-- 2. workout_split_exercises: add exercise_id
ALTER TABLE workout_split_exercises ADD COLUMN exercise_id varchar(36) NULL;
ALTER TABLE workout_split_exercises ADD CONSTRAINT fk_split_ex_catalog FOREIGN KEY (exercise_id) REFERENCES exercises (id) ON DELETE SET NULL;

-- 3. workout_sessions: add started_at, ended_at, bodyweight_kg, client_request_id
ALTER TABLE workout_sessions ADD COLUMN started_at datetime(6) NULL;
ALTER TABLE workout_sessions ADD COLUMN ended_at datetime(6) NULL;
ALTER TABLE workout_sessions ADD COLUMN bodyweight_kg numeric(6, 2) NULL;
ALTER TABLE workout_sessions ADD COLUMN client_request_id varchar(36) NULL;
ALTER TABLE workout_sessions ADD UNIQUE KEY workout_sessions_user_client_req_idx (user_id, client_request_id);

-- 4. workout_session_sets: add exercise_id, duration_seconds, rpe, set_type, and check constraints
ALTER TABLE workout_session_sets ADD COLUMN exercise_id varchar(36) NULL;
ALTER TABLE workout_session_sets ADD COLUMN duration_seconds int NULL;
ALTER TABLE workout_session_sets ADD COLUMN rpe numeric(3, 1) NULL;
ALTER TABLE workout_session_sets ADD COLUMN set_type varchar(20) NOT NULL DEFAULT 'normal';
ALTER TABLE workout_session_sets ADD CONSTRAINT fk_session_sets_catalog FOREIGN KEY (exercise_id) REFERENCES exercises (id) ON DELETE SET NULL;

ALTER TABLE workout_session_sets ADD CONSTRAINT chk_set_reps CHECK (reps >= 0 AND reps <= 1000);
ALTER TABLE workout_session_sets ADD CONSTRAINT chk_set_weight CHECK (weight_kg IS NULL OR (weight_kg >= 0 AND weight_kg <= 1000));
ALTER TABLE workout_session_sets ADD CONSTRAINT chk_set_duration CHECK (duration_seconds IS NULL OR (duration_seconds >= 0 AND duration_seconds <= 86400));

-- 5. Backfill exercise_id by canonical name
UPDATE workout_split_exercises wse
JOIN exercises e ON lower(trim(wse.exercise_name)) = lower(e.name)
SET wse.exercise_id = e.id;

UPDATE workout_session_sets wss
JOIN exercises e ON lower(trim(wss.exercise_name)) = lower(e.name)
SET wss.exercise_id = e.id;

-- Backfill exercise_id by aliases
UPDATE workout_split_exercises wse
JOIN exercises e ON JSON_CONTAINS(lower(e.aliases), JSON_QUOTE(lower(trim(wse.exercise_name))))
SET wse.exercise_id = e.id
WHERE wse.exercise_id IS NULL;

UPDATE workout_session_sets wss
JOIN exercises e ON JSON_CONTAINS(lower(e.aliases), JSON_QUOTE(lower(trim(wss.exercise_name))))
SET wss.exercise_id = e.id
WHERE wss.exercise_id IS NULL;
