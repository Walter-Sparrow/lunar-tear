-- +goose Up
UPDATE user_big_hunt_weekly_max_scores
SET big_hunt_weekly_version = big_hunt_weekly_version + 28800000
WHERE big_hunt_weekly_version % 86400000 = 0;

UPDATE user_big_hunt_weekly_statuses
SET big_hunt_weekly_version = big_hunt_weekly_version + 28800000
WHERE big_hunt_weekly_version % 86400000 = 0;

-- +goose Down
UPDATE user_big_hunt_weekly_statuses
SET big_hunt_weekly_version = big_hunt_weekly_version - 28800000
WHERE big_hunt_weekly_version % 86400000 = 28800000;

UPDATE user_big_hunt_weekly_max_scores
SET big_hunt_weekly_version = big_hunt_weekly_version - 28800000
WHERE big_hunt_weekly_version % 86400000 = 28800000;
