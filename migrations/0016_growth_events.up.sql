CREATE TABLE growth_events (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NULL,
    event_name varchar(50) NOT NULL,
    metadata json NOT NULL,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY growth_events_name_created_idx (event_name, created_at DESC),
    KEY growth_events_user_created_idx (user_id, created_at DESC),
    KEY growth_events_created_at_idx (created_at DESC),
    CONSTRAINT fk_events_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
