-- +goose Up
CREATE TABLE IF NOT EXISTS user_mission_pass_points (
    user_id                          INTEGER NOT NULL REFERENCES users(user_id),
    mission_pass_id                  INTEGER NOT NULL,
    point                            INTEGER NOT NULL DEFAULT 0,
    premium_reward_received_level    INTEGER NOT NULL DEFAULT 0,
    no_premium_reward_received_level INTEGER NOT NULL DEFAULT 0,
    latest_version                   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, mission_pass_id)
);

-- +goose Down
DROP TABLE IF EXISTS user_mission_pass_points;
