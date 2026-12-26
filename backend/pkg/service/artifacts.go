package service

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

func (a *API) handleArtifactTree(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	task, err := a.tasks.Get(rctx, id)
	if err != nil {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "任务不存在"})
	}
	tree, fileCount, totalBytes, err := biz.BuildArtifactTree(task.OutputDir)
	if err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"task_id":     task.ID,
		"output_dir":  task.OutputDir,
		"file_count":  fileCount,
		"total_bytes": totalBytes,
		"tree":        tree,
	})
}

func contentTypeForFile(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mid", ".midi":
		return "audio/midi"
	case ".musicxml", ".xml":
		return "application/xml; charset=utf-8"
	case ".pdf":
		return "application/pdf"
	case ".json":
		return "application/json; charset=utf-8"
	case ".csv":
		return "text/csv; charset=utf-8"
	case ".txt", ".md", ".log":
		return "text/plain; charset=utf-8"
	case ".wav":
		return "audio/wav"
	case ".mp3":
		return "audio/mpeg"
	case ".flac":
		return "audio/flac"
	case ".ogg":
		return "audio/ogg"
	case ".m4a":
		return "audio/mp4"
	default:
		if mt := mime.TypeByExtension(filepath.Ext(path)); mt != "" {
			return mt
		}
		return "application/octet-stream"
	}
}

func (a *API) handleArtifactFile(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	task, err := a.tasks.Get(rctx, id)
	if err != nil {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "任务不存在"})
	}
	relPath := ctx.Query().Get("path")
	absPath, err := biz.ResolveArtifactPath(task.OutputDir, relPath)
	if err != nil {
		if errors.Is(err, biz.ErrInvalidArtifactPath) {
			return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "非法的产物文件路径"})
		}
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	info, err := os.Stat(absPath)
	if err != nil || info.IsDir() {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "产物文件不存在"})
	}
	f, err := os.Open(absPath)
	if err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	defer f.Close()

	w := ctx.Response()
	w.Header().Set("Content-Type", contentTypeForFile(absPath))
	if ctx.Query().Get("download") == "1" {
		escaped := url.PathEscape(filepath.Base(absPath))
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", escaped))
	}
	http.ServeContent(w, ctx.Request(), info.Name(), info.ModTime(), f)
	return nil
}

func (a *API) handleArtifactZip(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	task, err := a.tasks.Get(rctx, id)
	if err != nil {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "任务不存在"})
	}
	info, err := os.Stat(task.OutputDir)
	if err != nil || !info.IsDir() {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "该任务尚无产物目录"})
	}

	zipName := task.Name + ".zip"
	if strings.TrimSpace(task.Name) == "" {
		zipName = task.ID + ".zip"
	}
	w := ctx.Response()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(zipName)))
	w.WriteHeader(http.StatusOK)
	return biz.WriteDirectoryZip(task.OutputDir, w)
}
