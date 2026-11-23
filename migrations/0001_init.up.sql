-- Core schema: users, sessions, habits, daily_progress, streak_shields

CREATE TABLE users (
    id varchar(36) PRIMARY KEY,
    username varchar(191) NOT NULL,
    password_hash text NOT NULL,
    display_name varchar(191) NOT NULL,
    xp integer NOT NULL DEFAULT 0,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    UNIQUE KEY users_username_idx (username),
    KEY users_xp_desc_idx (xp DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE sessions (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    token_hash varbinary(64) NOT NULL,
    expires_at datetime(6) NOT NULL,
    revoked_at datetime(6) NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY sessions_token_hash_idx (token_hash),
    KEY sessions_user_id_idx (user_id),
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE habits (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    name varchar(50) NOT NULL,
    color varchar(20) NOT NULL DEFAULT '#6366f1',
    icon varchar(50) NOT NULL DEFAULT 'fa-solid fa-star',
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    UNIQUE KEY habits_user_name_idx (user_id, name),
    CONSTRAINT fk_habits_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE daily_progress (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    date date NOT NULL,
    completed_habits json NOT NULL,
    learning_hours numeric(4, 2) NOT NULL DEFAULT 0.00,
    mood ENUM('Great', 'Good', 'Average', 'Bad') NOT NULL DEFAULT 'Average',
    notes text,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    UNIQUE KEY daily_progress_user_date_idx (user_id, date),
    CONSTRAINT fk_daily_progress_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE streak_shields (
    user_id varchar(36) PRIMARY KEY,
    shield_count integer NOT NULL DEFAULT 0,
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    CONSTRAINT fk_streak_shields_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
