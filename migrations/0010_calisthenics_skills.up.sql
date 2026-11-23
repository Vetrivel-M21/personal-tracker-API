CREATE TABLE unlocked_calisthenics_skills (
    user_id varchar(36) NOT NULL,
    skill_id varchar(100) NOT NULL,
    unlocked_at datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (user_id, skill_id),
    CONSTRAINT fk_skills_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
