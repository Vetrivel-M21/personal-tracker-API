ALTER TABLE max_rep_attempts ADD COLUMN session_duration_sec int NULL;
ALTER TABLE max_rep_attempts ADD COLUMN half_reps_rejected int NOT NULL DEFAULT 0;
ALTER TABLE max_rep_attempts ADD COLUMN avg_rep_duration_ms int NULL;
ALTER TABLE max_rep_attempts ADD COLUMN min_rep_duration_ms int NULL;
ALTER TABLE max_rep_attempts ADD COLUMN engine_version varchar(16) NULL;
ALTER TABLE max_rep_attempts ADD COLUMN rep_durations_json text NULL;
ALTER TABLE max_rep_attempts ADD COLUMN flagged_reason varchar(120) NULL;

ALTER TABLE max_rep_attempts ADD KEY max_rep_attempts_lb_idx (status, exercise, created_at, user_id, reps);

ALTER TABLE users ADD COLUMN arena_banned boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN arena_banned_reason varchar(200) NULL;

CREATE TABLE IF NOT EXISTS attempt_reports (
    id varchar(36) PRIMARY KEY,
    attempt_id varchar(36) NOT NULL,
    reporter_id varchar(36) NOT NULL,
    reason varchar(64) NOT NULL,
    details varchar(300) NULL,
    status varchar(20) NOT NULL DEFAULT 'open',
    reviewed_by varchar(36) NULL,
    reviewed_at datetime(6) NULL,
    review_notes varchar(300) NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY attempt_reports_attempt_reporter_idx (attempt_id, reporter_id),
    KEY attempt_reports_status_created_idx (status, created_at),
    CONSTRAINT fk_attempt_reports_attempt FOREIGN KEY (attempt_id) REFERENCES max_rep_attempts (id) ON DELETE CASCADE,
    CONSTRAINT fk_attempt_reports_reporter FOREIGN KEY (reporter_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
