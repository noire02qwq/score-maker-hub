package biz

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type TaskStatus string

const (
	TaskStatusDraft     TaskStatus = "draft"
	TaskStatusQueued    TaskStatus = "queued"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

const (
	TaskTabAll       = "all"
	TaskTabDraft     = "draft"
	TaskTabQueue     = "queue"
	TaskTabCompleted = "completed"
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

type DashboardCounts struct {
	All       int `json:"all"`
	Draft     int `json:"draft"`
	Queue     int `json:"queue"`
	Completed int `json:"completed"`
}

type DashboardData struct {
	Counts DashboardCounts `json:"counts"`
	Recent struct {
		Draft     []Task `json:"draft"`
		Queue     []Task `json:"queue"`
		Completed []Task `json:"completed"`
	} `json:"recent"`
	Running *Task `json:"running"`
}

func StripExt(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	ext := filepath.Ext(base)
	if ext != "" && ext != base {
		base = strings.TrimSuffix(base, ext)
	}
	base = strings.TrimSpace(base)
	if base == "" {
		return "untitled"
	}
	return base
}

func sanitizeFolderName(name string) string {
	clean := strings.TrimSpace(name)
	for _, bad := range []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"} {
		clean = strings.ReplaceAll(clean, bad, "_")
	}
	clean = strings.Trim(clean, ". ")
	if clean == "" {
		return "task"
	}
	return clean
}

// SafeOutputDir 生成不覆盖已有目录的安全输出目录路径（重名自动追加 _2, _3...）。
func SafeOutputDir(parentDir, taskName string) string {
	folder := sanitizeFolderName(taskName)
	candidate := filepath.Join(parentDir, folder)
	for n := 2; ; n++ {
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
		candidate = filepath.Join(parentDir, fmt.Sprintf("%s_%d", folder, n))
		if n > 9999 {
			return filepath.Join(parentDir, fmt.Sprintf("%s_%d", folder, time.Now().UnixNano()))
		}
	}
}
