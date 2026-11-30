CREATE TABLE email_login_otps (
    email varchar(255) PRIMARY KEY,
    code_hash varchar(64) NOT NULL,
    expires_at datetime NOT NULL,
    created_at datetime NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE users ADD COLUMN needs_profile_setup boolean NOT NULL DEFAULT false;
