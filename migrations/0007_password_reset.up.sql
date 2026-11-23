ALTER TABLE users ADD COLUMN password_reset_code_hash varchar(255) NULL;
ALTER TABLE users ADD COLUMN password_reset_expires_at datetime(6) NULL;
ALTER TABLE users ADD COLUMN password_reset_attempts integer NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN password_reset_last_sent_at datetime(6) NULL;
