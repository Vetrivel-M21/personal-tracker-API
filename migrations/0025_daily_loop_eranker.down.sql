ALTER TABLE daily_progress DROP COLUMN weight_kg;
ALTER TABLE daily_progress DROP COLUMN sleep_quality;
ALTER TABLE daily_progress DROP COLUMN energy;
ALTER TABLE daily_progress DROP COLUMN habit_logs;

ALTER TABLE habits DROP COLUMN stat_type;
ALTER TABLE habits DROP COLUMN xp_reward;
ALTER TABLE habits DROP COLUMN unit;
ALTER TABLE habits DROP COLUMN target_value;
ALTER TABLE habits DROP COLUMN habit_type;
