CREATE TABLE kudos (
    id varchar(36) PRIMARY KEY,
    from_user_id varchar(36) NOT NULL,
    to_user_id varchar(36) NOT NULL,
    sent_date date NOT NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    UNIQUE KEY kudos_daily_unique_idx (from_user_id, to_user_id, sent_date),
    KEY kudos_to_user_idx (to_user_id),
    CONSTRAINT fk_kudos_from FOREIGN KEY (from_user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_kudos_to FOREIGN KEY (to_user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
