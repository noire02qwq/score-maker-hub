-- +goose Up
INSERT OR IGNORE INTO app_settings (key, value) VALUES
    ('locale', 'zh-CN');

-- +goose Down
DELETE FROM app_settings WHERE key = 'locale';
