-- +goose Up
CREATE TABLE IF NOT EXISTS `tasks` (
    `id` CHAR(36) NOT NULL PRIMARY KEY COMMENT '任务 UUID',
    `name` VARCHAR(255) NOT NULL COMMENT '任务名称（默认取上传音频去后缀文件名）',
    `model_id` ENUM('duet', 'muscriptor', 'transkun', 'bytedance', 'aria_amt') NOT NULL COMMENT '扒谱模型 ID',
    `status` ENUM('draft', 'queued', 'running', 'completed', 'failed') NOT NULL DEFAULT 'draft' COMMENT '任务状态',
    `queue_order` INT NULL COMMENT '排队顺序（仅 queued 状态有效，升序执行）',
    `input_filename` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '原始上传文件名',
    `input_path` VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '输入文件存储路径',
    `output_parent_dir` VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '用户配置输出父目录（空则用全局默认）',
    `output_dir` VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '实际输出目录',
    `model_config_json` JSON NULL COMMENT '模型专属参数 JSON',
    `progress` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '进度 0-100',
    `stage_text` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '当前阶段说明',
    `error_message` TEXT NULL COMMENT '错误信息',
    `duration_ms` BIGINT NULL COMMENT '执行耗时（毫秒）',
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    `started_at` DATETIME(3) NULL,
    `finished_at` DATETIME(3) NULL,
    INDEX `idx_tasks_status_order` (`status`, `queue_order`, `created_at`),
    INDEX `idx_tasks_updated_at` (`updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_settings` (
    `key` VARCHAR(64) NOT NULL PRIMARY KEY,
    `value` TEXT NOT NULL,
    `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO `app_settings` (`key`, `value`) VALUES
    ('theme', 'nord-stage'),
    ('hf_endpoint', 'https://hf-mirror.com'),
    ('default_output_dir', '/data/outputs');

-- +goose Down
DROP TABLE IF EXISTS `app_settings`;
DROP TABLE IF EXISTS `tasks`;
