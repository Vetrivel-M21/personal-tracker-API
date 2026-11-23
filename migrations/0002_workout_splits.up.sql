CREATE TABLE workout_splits (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    name varchar(191) NOT NULL,
    source varchar(20) NOT NULL DEFAULT 'custom',
    source_template_id varchar(191) NULL,
    is_active boolean NOT NULL DEFAULT false,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    KEY workout_splits_user_idx (user_id, is_active),
    CONSTRAINT fk_workout_splits_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE workout_split_days (
    id varchar(36) PRIMARY KEY,
    split_id varchar(36) NOT NULL,
    day_order integer NOT NULL,
    name varchar(191) NOT NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY workout_split_days_order_idx (split_id, day_order),
    CONSTRAINT fk_split_days_split FOREIGN KEY (split_id) REFERENCES workout_splits (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE workout_split_exercises (
    id varchar(36) PRIMARY KEY,
    split_day_id varchar(36) NOT NULL,
    exercise_order integer NOT NULL,
    exercise_name varchar(191) NOT NULL,
    target_sets integer NOT NULL DEFAULT 3,
    target_reps varchar(50) NOT NULL,
    notes text,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY split_ex_order_idx (split_day_id, exercise_order),
    CONSTRAINT fk_split_ex_day FOREIGN KEY (split_day_id) REFERENCES workout_split_days (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE workout_sessions (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    split_id varchar(36) NULL,
    split_day_id varchar(36) NULL,
    day_label varchar(191) NOT NULL,
    session_date date NOT NULL,
    notes text,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY workout_sessions_user_date_idx (user_id, session_date DESC),
    KEY workout_sessions_split_id_idx (split_id),
    CONSTRAINT fk_workout_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE workout_session_sets (
    id varchar(36) PRIMARY KEY,
    session_id varchar(36) NOT NULL,
    user_id varchar(36) NOT NULL,
    exercise_name varchar(191) NOT NULL,
    set_number integer NOT NULL,
    reps integer NOT NULL,
    weight_kg numeric(6, 2) NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY workout_session_sets_session_id_idx (session_id),
    KEY workout_session_sets_user_exercise_idx (user_id, exercise_name),
    CONSTRAINT fk_workout_session_sets_session FOREIGN KEY (session_id) REFERENCES workout_sessions (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
