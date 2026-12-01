-- +goose Up
CREATE TABLE pvp_seasons (
    season_id  INTEGER NOT NULL PRIMARY KEY,
    opened_at  INTEGER NOT NULL,
    closed_at  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE pvp_season_entries (
    season_id             INTEGER NOT NULL,
    user_id               INTEGER NOT NULL REFERENCES users(user_id),
    pvp_point             INTEGER NOT NULL,
    point_updated_at      INTEGER NOT NULL,
    attack_win_count      INTEGER NOT NULL DEFAULT 0,
    attack_lose_count     INTEGER NOT NULL DEFAULT 0,
    defense_win_count     INTEGER NOT NULL DEFAULT 0,
    defense_lose_count    INTEGER NOT NULL DEFAULT 0,
    defense_pvp_point     INTEGER NOT NULL DEFAULT 0,
    best_rank             INTEGER NOT NULL DEFAULT 0,
    final_rank            INTEGER NOT NULL DEFAULT 0,
    season_reward_claimed INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (season_id, user_id)
);

CREATE INDEX idx_pvp_season_entries_ranking ON pvp_season_entries (season_id, pvp_point DESC, point_updated_at, user_id);

CREATE TABLE pvp_matchings (
    user_id           INTEGER NOT NULL REFERENCES users(user_id),
    slot              INTEGER NOT NULL,
    opponent_user_id  INTEGER REFERENCES users(user_id),
    bot_id            INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, slot)
);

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

CREATE TABLE pvp_battles (
    battle_id               INTEGER PRIMARY KEY AUTOINCREMENT,
    season_id               INTEGER NOT NULL,
    weekly_version          INTEGER NOT NULL DEFAULT 0,
    attacker_user_id        INTEGER NOT NULL REFERENCES users(user_id),
    defender_user_id        INTEGER REFERENCES users(user_id),
    defender_bot_id         INTEGER NOT NULL DEFAULT 0,
    state                   INTEGER NOT NULL,
    started_at              INTEGER NOT NULL,
    finished_at             INTEGER NOT NULL DEFAULT 0,
    is_attacker_victory     INTEGER NOT NULL DEFAULT 0,
    attacker_before_point   INTEGER NOT NULL DEFAULT 0,
    attacker_after_point    INTEGER NOT NULL DEFAULT 0,
    attacker_before_rank    INTEGER NOT NULL DEFAULT 0,
    attacker_after_rank     INTEGER NOT NULL DEFAULT 0,
    defender_before_point   INTEGER NOT NULL DEFAULT 0,
    defender_after_point    INTEGER NOT NULL DEFAULT 0,
    defender_after_rank     INTEGER NOT NULL DEFAULT 0,
    attacker_deck_power     INTEGER NOT NULL,
    attacker_costume_ids    TEXT    NOT NULL,
    defender_deck_power     INTEGER NOT NULL,
    defender_costume_ids    TEXT    NOT NULL
);

CREATE INDEX idx_pvp_battles_attacker ON pvp_battles (attacker_user_id, season_id, finished_at DESC, battle_id DESC);
CREATE INDEX idx_pvp_battles_defender ON pvp_battles (defender_user_id, season_id, finished_at DESC, battle_id DESC);
CREATE INDEX idx_pvp_battles_week ON pvp_battles (weekly_version);

CREATE TABLE pvp_weekly_settlements (
    weekly_version  INTEGER NOT NULL PRIMARY KEY,
    settled_at      INTEGER NOT NULL
);

CREATE TABLE pvp_weekly_standings (
    weekly_version  INTEGER NOT NULL,
    user_id         INTEGER NOT NULL REFERENCES users(user_id),
    season_id       INTEGER NOT NULL,
    final_point     INTEGER NOT NULL,
    final_rank      INTEGER NOT NULL,
    PRIMARY KEY (weekly_version, user_id)
);

-- +goose Down
DROP TABLE IF EXISTS pvp_weekly_standings;
DROP TABLE IF EXISTS pvp_weekly_settlements;
DROP TABLE IF EXISTS pvp_battles;
DROP TABLE IF EXISTS pvp_bots;
DROP TABLE IF EXISTS pvp_matchings;
DROP TABLE IF EXISTS pvp_season_entries;
DROP TABLE IF EXISTS pvp_seasons;
