CREATE TABLE IF NOT EXISTS user_device_tokens (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    fcm_token varchar(512) NOT NULL,
    platform varchar(16) NOT NULL DEFAULT 'android',
    device_label varchar(100) NULL,
    app_version varchar(32) NULL,
    last_seen_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY user_device_tokens_token_idx (fcm_token),
    KEY user_device_tokens_user_idx (user_id),
    CONSTRAINT fk_device_tokens_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS notification_preferences (
    user_id varchar(36) PRIMARY KEY,
    push_enabled boolean NOT NULL DEFAULT true,
    morning_wakeup_enabled boolean NOT NULL DEFAULT true,
    morning_wakeup_time varchar(5) NOT NULL DEFAULT '07:30',
    workout_reminder_enabled boolean NOT NULL DEFAULT true,
    workout_reminder_time varchar(5) NOT NULL DEFAULT '18:00',
    habit_reminder_enabled boolean NOT NULL DEFAULT true,
    habit_reminder_time varchar(5) NOT NULL DEFAULT '20:00',
    streak_alert_enabled boolean NOT NULL DEFAULT true,
    streak_alert_time varchar(5) NOT NULL DEFAULT '21:00',
    social_enabled boolean NOT NULL DEFAULT true,
    quiet_start varchar(5) NOT NULL DEFAULT '22:30',
    quiet_end varchar(5) NOT NULL DEFAULT '06:30',
    updated_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    CONSTRAINT fk_notif_prefs_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS notification_deliveries (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    notif_type varchar(40) NOT NULL,
    local_date date NOT NULL,
    sent_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY notif_deliveries_unique_idx (user_id, notif_type, local_date),
    CONSTRAINT fk_notif_deliveries_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
