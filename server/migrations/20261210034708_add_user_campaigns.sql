-- +goose Up
CREATE TABLE user_beginner_campaign (
    user_id                    INTEGER PRIMARY KEY REFERENCES users(user_id),
    beginner_campaign_id       INTEGER NOT NULL,
    campaign_register_datetime INTEGER NOT NULL,
    latest_version             INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE user_comeback_campaign (
    user_id              INTEGER PRIMARY KEY REFERENCES users(user_id),
    comeback_campaign_id INTEGER NOT NULL,
    comeback_datetime    INTEGER NOT NULL,
    latest_version       INTEGER NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE IF EXISTS user_comeback_campaign;

DROP TABLE IF EXISTS user_beginner_campaign;
