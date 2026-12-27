package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

type HFSettingsFunc func(ctx context.Context) (token, endpoint string)

// RuntimeExecutor 将任务分派至 Python 薄运行时（runtime-band / runtime-piano）并流式解析 NDJSON。
type RuntimeExecutor struct {
	bandURL    string
	pianoURL   string
	hfSettings HFSettingsFunc
	http       *http.Client
}

func NewRuntimeExecutor(bandURL, pianoURL string, hfSettings HFSettingsFunc) *RuntimeExecutor {
	return &RuntimeExecutor{
		bandURL:    strings.TrimRight(bandURL, "/"),
		pianoURL:   strings.TrimRight(pianoURL, "/"),
		hfSettings: hfSettings,
		http:       &http.Client{},
	}
}

func (e *RuntimeExecutor) baseForModel(modelID biz.ModelID) string {
	if modelID == biz.ModelMuScriptor {
		return e.bandURL
	}
	return e.pianoURL
}

func (e *RuntimeExecutor) Execute(ctx context.Context, task *biz.Task, onProgress func(int, string)) error {
	return e.ExecuteStream(ctx, task, onProgress, nil)
}

func (e *RuntimeExecutor) ExecuteStream(ctx context.Context, task *biz.Task, onProgress func(int, string), onEvent func(biz.TaskEvent)) error {
	base := e.baseForModel(task.ModelID)
	var hfToken, hfEndpoint string
	if e.hfSettings != nil {
		hfToken, hfEndpoint = e.hfSettings(ctx)
	}

	payload := map[string]any{
		"task_id":     task.ID,
		"model_id":    task.ModelID,
		"input_path":  task.InputPath,
		"output_dir":  task.OutputDir,
		"config":      task.ModelConfig,
		"hf_token":    hfToken,
		"hf_endpoint": hfEndpoint,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/internal/execute", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			e.CancelRemote(context.Background(), task.ModelID, task.ID)
			return ctx.Err()
		}
		return fmt.Errorf("调用运行时失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("运行时返回错误状态 HTTP %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		if ctx.Err() != nil {
			e.CancelRemote(context.Background(), task.ModelID, task.ID)
			return ctx.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var ev biz.TaskEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "progress":
			if onProgress != nil {
				onProgress(ev.Progress, ev.Stage)
			}
		case "error":
			if ev.Error != "" {
				return fmt.Errorf("%s", ev.Error)
			}
			return fmt.Errorf("模型运行时执行失败")
		case "complete":
			e.tryEngraveDuETPDF(ctx, task)
			return nil
		default:
			if onEvent != nil {
				onEvent(ev)
			}
		}
	}
	if ctx.Err() != nil {
		e.CancelRemote(context.Background(), task.ModelID, task.ID)
		return ctx.Err()
	}
	return scanner.Err()
}

func (e *RuntimeExecutor) tryEngraveDuETPDF(ctx context.Context, task *biz.Task) {
	if task.ModelID != biz.ModelDuET || task.OutputDir == "" {
		return
	}
	if task.ModelConfig != nil {
		if v, ok := task.ModelConfig["render_pdf"].(bool); ok && !v {
			return
		}
	}
	xmlPath := filepath.Join(task.OutputDir, "score.musicxml")
	pdfPath := filepath.Join(task.OutputDir, "score.pdf")
	if _, err := os.Stat(xmlPath); err != nil {
		return
	}
	if _, err := os.Stat(pdfPath); err == nil {
		return
	}
	body, err := json.Marshal(map[string]string{
		"musicxml_path":   xmlPath,
		"output_pdf_path": pdfPath,
	})
	if err != nil {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodPost, e.bandURL+"/internal/engrave-pdf", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.http.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}

func (e *RuntimeExecutor) CancelRemote(ctx context.Context, modelID biz.ModelID, taskID string) {
	base := e.baseForModel(modelID)
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodPost, base+"/internal/cancel/"+taskID, nil)
	if err != nil {
		return
	}
	resp, err := e.http.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}
