-- +goose Up
CREATE TABLE user_event_quest_daily_group_reward (
    user_id                                        INTEGER PRIMARY KEY REFERENCES users(user_id),
    last_reward_receive_event_quest_daily_group_id INTEGER NOT NULL,
    last_reward_receive_datetime                   INTEGER NOT NULL,
    latest_version                                 INTEGER NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE IF EXISTS user_event_quest_daily_group_reward;
