-- +goose Up
CREATE TABLE user_pvp_status (
    user_id                                  INTEGER NOT NULL PRIMARY KEY REFERENCES users(user_id),
    stamina_milli_value                      INTEGER NOT NULL DEFAULT 0,
    stamina_update_datetime                  INTEGER NOT NULL DEFAULT 0,
    latest_reward_receive_pvp_season_id      INTEGER NOT NULL DEFAULT 0,
    latest_reward_receive_pvp_weekly_version INTEGER NOT NULL DEFAULT 0,
    win_streak_count                         INTEGER NOT NULL DEFAULT 0,
    win_streak_count_update_datetime         INTEGER NOT NULL DEFAULT 0,
    latest_version                           INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE user_pvp_defense_deck (
    user_id          INTEGER NOT NULL PRIMARY KEY REFERENCES users(user_id),
    user_deck_number INTEGER NOT NULL DEFAULT 0,
    latest_version   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE user_pvp_weekly_results (
    user_id            INTEGER NOT NULL REFERENCES users(user_id),
    pvp_weekly_version INTEGER NOT NULL DEFAULT 0,
    pvp_season_id      INTEGER NOT NULL DEFAULT 0,
    group_id           INTEGER NOT NULL DEFAULT 0,
    final_point        INTEGER NOT NULL DEFAULT 0,
    final_rank         INTEGER NOT NULL DEFAULT 0,
    latest_version     INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, pvp_weekly_version)
);

INSERT INTO user_pvp_status (user_id) SELECT user_id FROM users;

INSERT INTO user_pvp_defense_deck (user_id) SELECT user_id FROM users;

-- +goose Down
DROP TABLE IF EXISTS user_pvp_weekly_results;
DROP TABLE IF EXISTS user_pvp_defense_deck;
DROP TABLE IF EXISTS user_pvp_status;
