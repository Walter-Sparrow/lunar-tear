-- +goose Up
ALTER TABLE user_pvp_status ADD COLUMN latest_match_rank INTEGER NOT NULL DEFAULT 0;

ALTER TABLE user_main_quest ADD COLUMN latest_rhythm_quest_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN latest_rhythm_tap_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN latest_rhythm_report_datetime INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_main_quest DROP COLUMN latest_rhythm_report_datetime;
ALTER TABLE user_main_quest DROP COLUMN latest_rhythm_tap_count;
ALTER TABLE user_main_quest DROP COLUMN latest_rhythm_quest_id;

ALTER TABLE user_pvp_status DROP COLUMN latest_match_rank;
