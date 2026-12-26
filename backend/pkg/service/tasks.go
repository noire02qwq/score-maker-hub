package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/uuid"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

func (a *API) handleDashboard(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	counts, err := a.tasks.Counts(rctx)
	if err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	drafts, _ := a.tasks.ListByTab(rctx, biz.TaskTabDraft)
	queue, _ := a.tasks.ListByTab(rctx, biz.TaskTabQueue)
	completed, _ := a.tasks.ListByTab(rctx, biz.TaskTabCompleted)

	limit := func(in []biz.Task, n int) []biz.Task {
		if len(in) > n {
			return in[:n]
		}
		if in == nil {
			return []biz.Task{}
		}
		return in
	}

	var data biz.DashboardData
	data.Counts = counts
	data.Recent.Draft = limit(drafts, 5)
	data.Recent.Queue = limit(queue, 5)
	data.Recent.Completed = limit(completed, 5)
	for i := range queue {
		if queue[i].Status == biz.TaskStatusRunning {
			cp := queue[i]
			data.Running = &cp
			break
		}
	}
	return writeJSON(ctx, http.StatusOK, data)
}

func (a *API) handleListTasks(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	tab := strings.TrimSpace(ctx.Query().Get("tab"))
	if tab == "" {
		tab = biz.TaskTabAll
	}
	tasks, err := a.tasks.ListByTab(rctx, tab)
	if err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	if tasks == nil {
		tasks = []biz.Task{}
	}
	counts, _ := a.tasks.Counts(rctx)
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"tab":    tab,
		"counts": counts,
		"tasks":  tasks,
	})
}

func (a *API) handleGetTask(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	t, err := a.tasks.Get(rctx, id)
	if err != nil {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "任务不存在"})
	}
	return writeJSON(ctx, http.StatusOK, t)
}

type createTaskJSON struct {
	Name            string         `json:"name"`
	ModelID         string         `json:"model_id"`
	OutputParentDir string         `json:"output_parent_dir"`
	ModelConfig     map[string]any `json:"model_config"`
	InputFilename   string         `json:"input_filename"`
}

func (a *API) handleCreateTask(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	_, _, _, defaultOut := a.loadEffectiveSettings(rctx)
	id := uuid.NewString()
	var name, modelID, parentDir, inputFilename, inputPath string
	var modelCfg map[string]any

	ct := ctx.Request().Header.Get("Content-Type")
	if strings.HasPrefix(strings.ToLower(ct), "multipart/form-data") {
		maxBytes := a.cfg.MaxUploadMB << 20
		if maxBytes <= 0 {
			maxBytes = 512 << 20
		}
		if err := ctx.Request().ParseMultipartForm(32 << 20); err != nil {
			return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "解析上传表单失败: " + err.Error()})
		}
		_ = maxBytes
		modelID = strings.TrimSpace(ctx.Request().FormValue("model_id"))
		parentDir = strings.TrimSpace(ctx.Request().FormValue("output_parent_dir"))
		name = strings.TrimSpace(ctx.Request().FormValue("name"))
		if rawCfg := strings.TrimSpace(ctx.Request().FormValue("model_config")); rawCfg != "" {
			_ = json.Unmarshal([]byte(rawCfg), &modelCfg)
		}
		file, header, err := ctx.Request().FormFile("file")
		if err == nil {
			defer file.Close()
			inputFilename = filepath.Base(header.Filename)
			if name == "" {
				name = biz.StripExt(inputFilename)
			}
			uploadDir := filepath.Join(a.cfg.Paths.UploadsDir, id)
			if err := os.MkdirAll(uploadDir, 0o755); err != nil {
				return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			}
			inputPath = filepath.Join(uploadDir, inputFilename)
			dst, err := os.Create(inputPath)
			if err != nil {
				return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			}
			if _, err := io.Copy(dst, file); err != nil {
				_ = dst.Close()
				return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			}
			_ = dst.Close()
		}
	} else {
		var req createTaskJSON
		if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
			return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "请求 JSON 格式无效"})
		}
		name = strings.TrimSpace(req.Name)
		modelID = strings.TrimSpace(req.ModelID)
		parentDir = strings.TrimSpace(req.OutputParentDir)
		inputFilename = strings.TrimSpace(req.InputFilename)
		modelCfg = req.ModelConfig
		if name == "" && inputFilename != "" {
			name = biz.StripExt(inputFilename)
		}
	}

	if modelID == "" {
		modelID = string(biz.ModelDuET)
	}
	if name == "" {
		name = "未命名任务"
	}
	if parentDir == "" {
		parentDir = defaultOut
	}
	if modelCfg == nil {
		for _, spec := range biz.ModelRegistry() {
			if string(spec.ID) == modelID {
				modelCfg = spec.DefaultConfig
				break
			}
		}
	}
	outputDir := biz.SafeOutputDir(parentDir, name)

	task := &biz.Task{
		ID:              id,
		Name:            name,
		ModelID:         biz.ModelID(modelID),
		Status:          biz.TaskStatusDraft,
		InputFilename:   inputFilename,
		InputPath:       inputPath,
		OutputParentDir: parentDir,
		OutputDir:       outputDir,
		ModelConfig:     modelCfg,
		Progress:        0,
		StageText:       "配置中",
	}
	if err := a.tasks.Create(rctx, task); err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	return writeJSON(ctx, http.StatusCreated, task)
}

type updateTaskRequest struct {
	Name            *string        `json:"name"`
	ModelID         *string        `json:"model_id"`
	OutputParentDir *string        `json:"output_parent_dir"`
	ModelConfig     map[string]any `json:"model_config"`
}

func (a *API) handleUpdateTask(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	t, err := a.tasks.Get(rctx, id)
	if err != nil {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "任务不存在"})
	}
	if t.Status == biz.TaskStatusRunning || t.Status == biz.TaskStatusQueued {
		return writeJSON(ctx, http.StatusConflict, map[string]any{"error": "排队或运行中的任务请先停止再编辑"})
	}
	var req updateTaskRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "请求 JSON 格式无效"})
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		t.Name = strings.TrimSpace(*req.Name)
	}
	if req.ModelID != nil && strings.TrimSpace(*req.ModelID) != "" {
		t.ModelID = biz.ModelID(strings.TrimSpace(*req.ModelID))
	}
	if req.OutputParentDir != nil {
		t.OutputParentDir = strings.TrimSpace(*req.OutputParentDir)
		parent := t.OutputParentDir
		if parent == "" {
			_, _, _, parent = a.loadEffectiveSettings(rctx)
		}
		t.OutputDir = biz.SafeOutputDir(parent, t.Name)
	}
	if req.ModelConfig != nil {
		t.ModelConfig = req.ModelConfig
	}
	if err := a.tasks.Update(rctx, t); err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	return writeJSON(ctx, http.StatusOK, t)
}

func (a *API) handleStartTask(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	err := a.scheduler.Enqueue(rctx, id)
	switch {
	case err == nil:
		t, _ := a.tasks.Get(rctx, id)
		return writeJSON(ctx, http.StatusOK, t)
	case errors.Is(err, biz.ErrInvalidTaskState):
		return writeJSON(ctx, http.StatusConflict, map[string]any{"error": "任务已在排队或运行中"})
	default:
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": err.Error()})
	}
}

func (a *API) handleStopTask(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	err := a.scheduler.Stop(rctx, id)
	switch {
	case err == nil:
		return writeJSON(ctx, http.StatusOK, map[string]any{"id": id, "stopped": true})
	case errors.Is(err, biz.ErrInvalidTaskState):
		return writeJSON(ctx, http.StatusConflict, map[string]any{"error": "仅排队或运行中的任务可停止"})
	default:
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": err.Error()})
	}
}

type reorderQueueRequest struct {
	TaskIDs []string `json:"task_ids"`
}

func (a *API) handleReorderQueue(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var req reorderQueueRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "请求 JSON 格式无效"})
	}
	err := a.scheduler.Reorder(rctx, req.TaskIDs)
	switch {
	case err == nil:
		queue, _ := a.tasks.ListByTab(rctx, biz.TaskTabQueue)
		return writeJSON(ctx, http.StatusOK, map[string]any{"tasks": queue})
	case errors.Is(err, biz.ErrCannotReorderRunning):
		return writeJSON(ctx, http.StatusConflict, map[string]any{"error": "正在运行的任务锁定置顶，不可拖动排序"})
	default:
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": err.Error()})
	}
}

func (a *API) handleDeleteTask(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	delFiles := strings.EqualFold(ctx.Query().Get("delete_files"), "true")
	err := a.scheduler.Delete(rctx, id, delFiles)
	switch {
	case err == nil:
		return writeJSON(ctx, http.StatusOK, map[string]any{"id": id, "deleted": true, "deleted_files": delFiles})
	case errors.Is(err, biz.ErrTaskRunning):
		return writeJSON(ctx, http.StatusConflict, map[string]any{"error": "运行中的任务请先停止再删除"})
	case errors.Is(err, biz.ErrUnsafeOutputPath):
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "输出目录超出允许根路径，已拒绝物理删除"})
	default:
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": err.Error()})
	}
}
