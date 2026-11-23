ALTER TABLE users ADD COLUMN email_verified boolean NOT NULL DEFAULT true;
ALTER TABLE users ADD COLUMN email_verification_code_hash varchar(255) NULL;
ALTER TABLE users ADD COLUMN email_verification_expires_at datetime(6) NULL;
ALTER TABLE users ADD COLUMN email_verification_attempts integer NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN email_verification_last_sent_at datetime(6) NULL;
