-- +goose Up
DROP TABLE pvp_bots;

CREATE TABLE pvp_bots (
    bot_id                      INTEGER NOT NULL PRIMARY KEY,
    season_id                   INTEGER NOT NULL,
    name                        TEXT    NOT NULL,
    level                       INTEGER NOT NULL,
    pvp_point                   INTEGER NOT NULL,
    deck_power                  INTEGER NOT NULL,
    most_powerful_costume_id    INTEGER NOT NULL,
    costume_ids                 TEXT    NOT NULL,
    main_weapon_attribute_types TEXT    NOT NULL,
    deck                        BLOB    NOT NULL
);

CREATE INDEX idx_pvp_bots_ranking ON pvp_bots (season_id, pvp_point DESC);

DELETE FROM pvp_matchings WHERE bot_id != 0;

-- +goose Down
DROP TABLE pvp_bots;

CREATE TABLE pvp_bots (
    bot_id                      INTEGER NOT NULL PRIMARY KEY,
    owner_user_id               INTEGER NOT NULL REFERENCES users(user_id),
    name                        TEXT    NOT NULL,
    level                       INTEGER NOT NULL,
    pvp_point                   INTEGER NOT NULL,
    deck_power                  INTEGER NOT NULL,
    most_powerful_costume_id    INTEGER NOT NULL,
    costume_ids                 TEXT    NOT NULL,
    main_weapon_attribute_types TEXT    NOT NULL,
    deck                        BLOB    NOT NULL,
    created_at                  INTEGER NOT NULL
);

CREATE INDEX idx_pvp_bots_owner ON pvp_bots (owner_user_id);

DELETE FROM pvp_matchings WHERE bot_id != 0;
