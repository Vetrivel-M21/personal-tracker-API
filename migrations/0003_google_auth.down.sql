ALTER TABLE users DROP KEY users_google_id_idx;
ALTER TABLE users DROP KEY users_email_idx;
ALTER TABLE users DROP COLUMN google_id;
ALTER TABLE users DROP COLUMN email;
ALTER TABLE users DROP COLUMN has_password;
