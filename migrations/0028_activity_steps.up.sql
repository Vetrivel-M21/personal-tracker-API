CREATE TABLE IF NOT EXISTS user_activity_goals (
    user_id varchar(36) PRIMARY KEY,
    step_goal int NOT NULL DEFAULT 8000,
    active_goal_minutes int NOT NULL DEFAULT 30,
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    CONSTRAINT fk_activity_goals_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS daily_activity (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    activity_date date NOT NULL,
    steps int NOT NULL DEFAULT 0,
    step_goal int NOT NULL DEFAULT 8000,
    active_minutes int NOT NULL DEFAULT 0,
    active_goal_minutes int NOT NULL DEFAULT 30,
    distance_meters int NOT NULL DEFAULT 0,
    calories_kcal int NOT NULL DEFAULT 0,
    source varchar(24) NOT NULL DEFAULT 'sensor',
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    UNIQUE KEY daily_activity_user_date_idx (user_id, activity_date),
    KEY daily_activity_user_idx (user_id),
    CONSTRAINT fk_daily_activity_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

