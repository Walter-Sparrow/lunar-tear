-- +goose Up
CREATE TABLE IF NOT EXISTS user_webview_panel_missions (
    user_id                       INTEGER NOT NULL REFERENCES users(user_id),
    webview_panel_mission_page_id INTEGER NOT NULL,
    reward_receive_datetime       INTEGER NOT NULL DEFAULT 0,
    latest_version                INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, webview_panel_mission_page_id)
);

-- +goose Down
DROP TABLE IF EXISTS user_webview_panel_missions;
