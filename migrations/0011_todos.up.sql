CREATE TABLE todos (
    id varchar(36) PRIMARY KEY,
    user_id varchar(36) NOT NULL,
    title text NOT NULL,
    completed boolean NOT NULL DEFAULT false,
    created_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    KEY todos_user_id_idx (user_id, created_at),
    CONSTRAINT fk_todos_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
