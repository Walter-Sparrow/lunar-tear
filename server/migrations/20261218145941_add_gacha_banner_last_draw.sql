-- +goose Up
ALTER TABLE user_gacha_banners ADD COLUMN last_draw_datetime INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_gacha_banners DROP COLUMN last_draw_datetime;
