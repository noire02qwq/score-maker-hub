-- +goose Up
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL,
    model_id TEXT NOT NULL CHECK (model_id IN ('duet', 'muscriptor', 'transkun', 'bytedance', 'aria_amt')),
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'queued', 'running', 'completed', 'failed')),
    queue_order INTEGER NULL,
    input_filename TEXT NOT NULL DEFAULT '',
    input_path TEXT NOT NULL DEFAULT '',
    output_parent_dir TEXT NOT NULL DEFAULT '',
    output_dir TEXT NOT NULL DEFAULT '',
    model_config_json TEXT NULL,
    progress INTEGER NOT NULL DEFAULT 0,
    stage_text TEXT NOT NULL DEFAULT '',
    error_message TEXT NULL,
    duration_ms INTEGER NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    started_at TEXT NULL,
    finished_at TEXT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status_order ON tasks (status, queue_order, created_at);
CREATE INDEX IF NOT EXISTS idx_tasks_updated_at ON tasks (updated_at);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT NOT NULL PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

INSERT OR IGNORE INTO app_settings (key, value) VALUES
    ('theme', 'nord-stage'),
    ('hf_endpoint', 'https://hf-mirror.com'),
    ('default_output_dir', './data/outputs');

-- +goose Down
DROP TABLE IF EXISTS app_settings;
DROP TABLE IF EXISTS tasks;
