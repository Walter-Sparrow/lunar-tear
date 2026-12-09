-- +goose Up
CREATE TABLE user_play_history (
    user_id       INTEGER NOT NULL REFERENCES users(user_id),
    history_type  INTEGER NOT NULL,
    count         INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, history_type)
);

CREATE TABLE user_play_history_activity (
    user_id   INTEGER NOT NULL REFERENCES users(user_id),
    category  INTEGER NOT NULL,
    day       INTEGER NOT NULL,
    events    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, category, day)
);

ALTER TABLE user_pvp_status ADD COLUMN best_win_streak_count INTEGER NOT NULL DEFAULT 0;

UPDATE user_pvp_status SET best_win_streak_count = win_streak_count;

-- +goose Down
ALTER TABLE user_pvp_status DROP COLUMN best_win_streak_count;

DROP TABLE IF EXISTS user_play_history_activity;

DROP TABLE IF EXISTS user_play_history;
