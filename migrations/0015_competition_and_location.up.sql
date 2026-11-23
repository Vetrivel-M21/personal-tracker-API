-- Migration 0015: Location, Max-Rep Competition Attempts, Leaderboards, and Referrals

-- 1. Add location, referral and admin columns to users
ALTER TABLE users ADD COLUMN area text;
ALTER TABLE users ADD COLUMN district text;
ALTER TABLE users ADD COLUMN state text;
ALTER TABLE users ADD COLUMN referral_code varchar(16) UNIQUE;
ALTER TABLE users ADD COLUMN invited_by uuid REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN is_admin boolean NOT NULL DEFAULT false;

-- Backfill unique referral codes for any existing users
UPDATE users
SET referral_code = upper(substr(md5(id::text || gen_random_uuid()::text), 1, 8))
WHERE referral_code IS NULL;

ALTER TABLE users ALTER COLUMN referral_code SET NOT NULL;

-- Indexes on users for location lookups and referrals
CREATE INDEX users_location_idx ON users (state, district, area);
CREATE INDEX users_invited_by_idx ON users (invited_by);
CREATE INDEX users_referral_code_lower_idx ON users (lower(referral_code));

-- 2. Max-rep attempts table
CREATE TABLE max_rep_attempts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    exercise text NOT NULL CHECK (exercise IN ('pushup', 'pullup')),
    reps integer NOT NULL CHECK (reps >= 0),
    proof_type text NOT NULL CHECK (proof_type IN ('manual', 'video', 'ai_count')),
    video_url text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    verified_at timestamptz,
    verified_by uuid REFERENCES users (id) ON DELETE SET NULL,
    review_notes text
);

-- Indexes for max_rep_attempts
CREATE INDEX max_rep_attempts_user_id_idx ON max_rep_attempts (user_id);
CREATE INDEX max_rep_attempts_status_exercise_idx ON max_rep_attempts (status, exercise, reps DESC);
CREATE INDEX max_rep_attempts_created_at_idx ON max_rep_attempts (created_at);

-- Partial indexes for ultra-fast leaderboard queries on verified attempts
CREATE INDEX max_rep_attempts_verified_all_time_idx ON max_rep_attempts (exercise, reps DESC, user_id) WHERE status = 'verified';
CREATE INDEX max_rep_attempts_verified_weekly_idx ON max_rep_attempts (exercise, created_at DESC, reps DESC, user_id) WHERE status = 'verified';

