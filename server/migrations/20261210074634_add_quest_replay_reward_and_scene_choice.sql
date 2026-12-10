-- +goose Up
CREATE TABLE user_quest_replay_flow_reward_groups (
    user_id                           INTEGER NOT NULL REFERENCES users(user_id),
    quest_replay_flow_reward_group_id INTEGER NOT NULL,
    receive_datetime                  INTEGER NOT NULL DEFAULT 0,
    latest_version                    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, quest_replay_flow_reward_group_id)
);

CREATE TABLE user_quest_scene_choices (
    user_id                        INTEGER NOT NULL REFERENCES users(user_id),
    quest_scene_choice_grouping_id INTEGER NOT NULL,
    quest_scene_choice_effect_id   INTEGER NOT NULL DEFAULT 0,
    latest_version                 INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, quest_scene_choice_grouping_id)
);

CREATE TABLE user_quest_scene_choice_histories (
    user_id                      INTEGER NOT NULL REFERENCES users(user_id),
    quest_scene_choice_effect_id INTEGER NOT NULL,
    choice_datetime              INTEGER NOT NULL DEFAULT 0,
    latest_version               INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, quest_scene_choice_effect_id)
);

-- +goose Down
DROP TABLE IF EXISTS user_quest_scene_choice_histories;

DROP TABLE IF EXISTS user_quest_scene_choices;

DROP TABLE IF EXISTS user_quest_replay_flow_reward_groups;
