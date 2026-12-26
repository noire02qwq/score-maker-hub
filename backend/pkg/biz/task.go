package biz

import "time"

type TaskStatus string

const (
	TaskStatusDraft     TaskStatus = "draft"
	TaskStatusQueued    TaskStatus = "queued"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

type Task struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ModelID         ModelID        `json:"model_id"`
	Status          TaskStatus     `json:"status"`
	QueueOrder      *int           `json:"queue_order,omitempty"`
	InputFilename   string         `json:"input_filename"`
	InputPath       string         `json:"input_path"`
	OutputParentDir string         `json:"output_parent_dir"`
	OutputDir       string         `json:"output_dir"`
	ModelConfig     map[string]any `json:"model_config"`
	Progress        int            `json:"progress"`
	StageText       string         `json:"stage_text"`
	ErrorMessage    string         `json:"error_message,omitempty"`
	DurationMs      *int64         `json:"duration_ms,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	StartedAt       *time.Time     `json:"started_at,omitempty"`
	FinishedAt      *time.Time     `json:"finished_at,omitempty"`
}
