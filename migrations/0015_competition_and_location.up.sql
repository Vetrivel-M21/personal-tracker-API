ALTER TABLE users ADD COLUMN area varchar(100) NULL;
ALTER TABLE users ADD COLUMN district varchar(100) NULL;
ALTER TABLE users ADD COLUMN state varchar(100) NULL;
ALTER TABLE users ADD COLUMN referral_code varchar(16) NULL;
ALTER TABLE users ADD COLUMN invited_by varchar(36) NULL;
ALTER TABLE users ADD COLUMN referred_by varchar(36) NULL;
ALTER TABLE users ADD COLUMN is_admin boolean NOT NULL DEFAULT false;

ALTER TABLE users ADD UNIQUE KEY users_referral_code_idx (referral_code);
ALTER TABLE users ADD KEY users_location_idx (state, district, area);
ALTER TABLE users ADD KEY users_invited_by_idx (invited_by);

CREATE TABLE max_rep_attempts (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    exercise varchar(20) NOT NULL,
    reps integer NOT NULL,
    proof_type varchar(20) NOT NULL,
    video_url text,
    status varchar(20) NOT NULL DEFAULT 'pending',
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    verified_at datetime(6) NULL,
    verified_by varchar(36) NULL,
    review_notes text,
    KEY max_rep_attempts_user_id_idx (user_id),
    KEY max_rep_attempts_status_exercise_idx (status, exercise, reps DESC),
    KEY max_rep_attempts_created_at_idx (created_at),
    KEY max_rep_attempts_verified_all_time_idx (exercise, reps DESC, user_id),
    CONSTRAINT fk_attempts_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
