CREATE TABLE focus_sessions (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    session_type varchar(30) NOT NULL DEFAULT 'Focus',
    duration_minutes integer NOT NULL,
    completed_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY focus_sessions_user_completed_idx (user_id, completed_at DESC),
    CONSTRAINT fk_focus_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
