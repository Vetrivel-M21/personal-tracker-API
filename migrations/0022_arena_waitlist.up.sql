ALTER TABLE users ADD COLUMN arena_waitlist boolean NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN timezone varchar(64) NOT NULL DEFAULT 'UTC';
ALTER TABLE quests ADD COLUMN session_id varchar(36) NULL;
ALTER TABLE quests ADD COLUMN suspicious boolean NOT NULL DEFAULT 0;
ALTER TABLE quests ADD COLUMN client_request_id varchar(64) NULL;
ALTER TABLE quests ADD UNIQUE KEY quests_user_client_req_idx (user_id, client_request_id);
ALTER TABLE workout_session_sets ADD COLUMN is_ticked boolean NOT NULL DEFAULT 1;
