-- Migration 0015 Down

DROP TABLE IF EXISTS max_rep_attempts;

DROP INDEX IF EXISTS users_referral_code_lower_idx;
DROP INDEX IF EXISTS users_invited_by_idx;
DROP INDEX IF EXISTS users_location_idx;

ALTER TABLE users DROP COLUMN IF EXISTS is_admin;
ALTER TABLE users DROP COLUMN IF EXISTS invited_by;
ALTER TABLE users DROP COLUMN IF EXISTS referral_code;
ALTER TABLE users DROP COLUMN IF EXISTS state;
ALTER TABLE users DROP COLUMN IF EXISTS district;
ALTER TABLE users DROP COLUMN IF EXISTS area;

