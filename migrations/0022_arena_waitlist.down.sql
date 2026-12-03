ALTER TABLE workout_session_sets DROP COLUMN is_ticked;
ALTER TABLE quests DROP INDEX quests_user_client_req_idx;
ALTER TABLE quests DROP COLUMN client_request_id;
ALTER TABLE quests DROP COLUMN suspicious;
ALTER TABLE quests DROP COLUMN session_id;
ALTER TABLE users DROP COLUMN timezone;
ALTER TABLE users DROP COLUMN arena_waitlist;
