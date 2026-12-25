DROP TABLE IF EXISTS attempt_reports;

ALTER TABLE users DROP COLUMN arena_banned_reason;
ALTER TABLE users DROP COLUMN arena_banned;

ALTER TABLE max_rep_attempts DROP INDEX max_rep_attempts_lb_idx;
ALTER TABLE max_rep_attempts DROP COLUMN flagged_reason;
ALTER TABLE max_rep_attempts DROP COLUMN rep_durations_json;
ALTER TABLE max_rep_attempts DROP COLUMN engine_version;
ALTER TABLE max_rep_attempts DROP COLUMN min_rep_duration_ms;
ALTER TABLE max_rep_attempts DROP COLUMN avg_rep_duration_ms;
ALTER TABLE max_rep_attempts DROP COLUMN half_reps_rejected;
ALTER TABLE max_rep_attempts DROP COLUMN session_duration_sec;
