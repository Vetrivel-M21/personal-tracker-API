ALTER TABLE habits ADD COLUMN habit_type varchar(16) NOT NULL DEFAULT 'boolean';
ALTER TABLE habits ADD COLUMN target_value int NOT NULL DEFAULT 1;
ALTER TABLE habits ADD COLUMN unit varchar(24) NOT NULL DEFAULT '';
ALTER TABLE habits ADD COLUMN xp_reward int NOT NULL DEFAULT 10;
ALTER TABLE habits ADD COLUMN stat_type varchar(8) NOT NULL DEFAULT 'VIT';

ALTER TABLE daily_progress ADD COLUMN habit_logs json NULL;
ALTER TABLE daily_progress ADD COLUMN energy tinyint NULL;
ALTER TABLE daily_progress ADD COLUMN sleep_quality tinyint NULL;
ALTER TABLE daily_progress ADD COLUMN weight_kg decimal(5,1) NULL;
