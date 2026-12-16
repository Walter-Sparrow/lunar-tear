-- +goose Up
ALTER TABLE user_main_quest ADD COLUMN quest_battle_quest_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_wave_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_character_death_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_max_damage INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_costume_skill_use_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_weapon_skill_use_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_companion_skill_use_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_critical_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_max_combo_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_total_recover_point INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_main_quest ADD COLUMN quest_battle_min_hp_percent INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_main_quest DROP COLUMN quest_battle_min_hp_percent;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_total_recover_point;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_max_combo_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_critical_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_companion_skill_use_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_weapon_skill_use_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_costume_skill_use_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_max_damage;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_character_death_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_wave_count;
ALTER TABLE user_main_quest DROP COLUMN quest_battle_quest_id;
