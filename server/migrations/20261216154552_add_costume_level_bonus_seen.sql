-- +goose Up
CREATE TABLE user_costume_level_bonus_seen (
    user_id    INTEGER NOT NULL REFERENCES users(user_id),
    costume_id INTEGER NOT NULL,
    seen_level INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, costume_id)
);

INSERT INTO user_costume_level_bonus_seen (user_id, costume_id, seen_level)
SELECT user_id, costume_id, MAX(level) FROM user_costumes GROUP BY user_id, costume_id;

-- +goose Down
DROP TABLE IF EXISTS user_costume_level_bonus_seen;
