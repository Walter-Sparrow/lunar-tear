-- +goose Up
ALTER TABLE user_explore ADD COLUMN latest_run_explore_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_explore ADD COLUMN latest_run_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_explore ADD COLUMN latest_run_finish_datetime INTEGER NOT NULL DEFAULT 0;

ALTER TABLE user_big_hunt_state ADD COLUMN latest_run_boss_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_big_hunt_state ADD COLUMN latest_run_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_big_hunt_state ADD COLUMN latest_run_knock_down_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_big_hunt_state ADD COLUMN latest_run_finish_datetime INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_big_hunt_state DROP COLUMN latest_run_finish_datetime;
ALTER TABLE user_big_hunt_state DROP COLUMN latest_run_knock_down_count;
ALTER TABLE user_big_hunt_state DROP COLUMN latest_run_score;
ALTER TABLE user_big_hunt_state DROP COLUMN latest_run_boss_id;

ALTER TABLE user_explore DROP COLUMN latest_run_finish_datetime;
ALTER TABLE user_explore DROP COLUMN latest_run_score;
ALTER TABLE user_explore DROP COLUMN latest_run_explore_id;
