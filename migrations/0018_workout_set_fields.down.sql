ALTER TABLE workout_session_sets DROP FOREIGN KEY fk_session_sets_catalog;
ALTER TABLE workout_session_sets DROP CHECK chk_set_reps;
ALTER TABLE workout_session_sets DROP CHECK chk_set_weight;
ALTER TABLE workout_session_sets DROP CHECK chk_set_duration;
ALTER TABLE workout_session_sets DROP COLUMN set_type;
ALTER TABLE workout_session_sets DROP COLUMN rpe;
ALTER TABLE workout_session_sets DROP COLUMN duration_seconds;
ALTER TABLE workout_session_sets DROP COLUMN exercise_id;

ALTER TABLE workout_sessions DROP INDEX workout_sessions_user_client_req_idx;
ALTER TABLE workout_sessions DROP COLUMN client_request_id;
ALTER TABLE workout_sessions DROP COLUMN bodyweight_kg;
ALTER TABLE workout_sessions DROP COLUMN ended_at;
ALTER TABLE workout_sessions DROP COLUMN started_at;

ALTER TABLE workout_split_exercises DROP FOREIGN KEY fk_split_ex_catalog;
ALTER TABLE workout_split_exercises DROP COLUMN exercise_id;

ALTER TABLE workout_split_days DROP COLUMN is_rest;
