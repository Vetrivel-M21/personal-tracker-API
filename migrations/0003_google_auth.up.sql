ALTER TABLE users ADD COLUMN google_id varchar(191) NULL;
ALTER TABLE users ADD COLUMN email varchar(191) NULL;
ALTER TABLE users ADD COLUMN has_password boolean NOT NULL DEFAULT true;
ALTER TABLE users ADD UNIQUE KEY users_google_id_idx (google_id);
ALTER TABLE users ADD UNIQUE KEY users_email_idx (email);
