CREATE TABLE IF NOT EXISTS xp_events (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    amount int NOT NULL,
    source varchar(30) NOT NULL,
    source_id varchar(36) NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY xp_events_user_idx (user_id, created_at),
    CONSTRAINT fk_xp_events_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_stats (
    user_id varchar(36) PRIMARY KEY,
    str_stat int NOT NULL DEFAULT 10,
    agi_stat int NOT NULL DEFAULT 10,
    vit_stat int NOT NULL DEFAULT 10,
    end_stat int NOT NULL DEFAULT 10,
    streak_shields int NOT NULL DEFAULT 1,
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    CONSTRAINT fk_user_stats_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS quests (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    quest_date date NOT NULL,
    `rank` varchar(10) NOT NULL DEFAULT 'E',
    status varchar(20) NOT NULL DEFAULT 'pending',
    title varchar(191) NOT NULL,
    description text NOT NULL,
    reward_xp int NOT NULL DEFAULT 100,
    started_at datetime(6) NULL,
    completed_at datetime(6) NULL,
    failure_reason text NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY quests_user_date_idx (user_id, quest_date),
    KEY quests_user_status_idx (user_id, status),
    CONSTRAINT fk_quests_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS quest_items (
    id varchar(36) PRIMARY KEY,
    quest_id varchar(36) NOT NULL,
    description varchar(191) NOT NULL,
    target_count int NOT NULL,
    current_count int NOT NULL DEFAULT 0,
    unit varchar(50) NOT NULL DEFAULT 'reps',
    stat_type varchar(10) NOT NULL DEFAULT 'STR',
    KEY quest_items_quest_idx (quest_id),
    CONSTRAINT fk_quest_items_quest FOREIGN KEY (quest_id) REFERENCES quests (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_titles (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    title_name varchar(100) NOT NULL,
    unlocked_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    is_active boolean NOT NULL DEFAULT false,
    KEY user_titles_user_idx (user_id),
    CONSTRAINT fk_user_titles_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
