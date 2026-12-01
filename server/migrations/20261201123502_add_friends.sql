-- +goose Up
CREATE TABLE friend_requests (
    from_user_id  INTEGER NOT NULL REFERENCES users(user_id),
    to_user_id    INTEGER NOT NULL REFERENCES users(user_id),
    created_at    INTEGER NOT NULL,
    PRIMARY KEY (from_user_id, to_user_id)
);

CREATE INDEX idx_friend_requests_to_user ON friend_requests (to_user_id);

CREATE TABLE friendships (
    user_id         INTEGER NOT NULL REFERENCES users(user_id),
    friend_user_id  INTEGER NOT NULL REFERENCES users(user_id),
    created_at      INTEGER NOT NULL,
    PRIMARY KEY (user_id, friend_user_id)
);

CREATE TABLE friend_cheers (
    from_user_id  INTEGER NOT NULL REFERENCES users(user_id),
    to_user_id    INTEGER NOT NULL REFERENCES users(user_id),
    day_version   INTEGER NOT NULL,
    sent_at       INTEGER NOT NULL,
    received_at   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (from_user_id, to_user_id, day_version)
);

CREATE INDEX idx_friend_cheers_to_user_day ON friend_cheers (to_user_id, day_version);

-- +goose Down
DROP TABLE IF EXISTS friend_cheers;
DROP TABLE IF EXISTS friendships;
DROP TABLE IF EXISTS friend_requests;
