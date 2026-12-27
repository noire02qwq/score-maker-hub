package service

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

type dirEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func resolveSafeDir(root, requested string) (string, bool) {
	cleanRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return "", false
	}
	target := cleanRoot
	if trimmed := strings.TrimSpace(requested); trimmed != "" {
		if filepath.IsAbs(trimmed) {
			target = filepath.Clean(trimmed)
		} else {
			target = filepath.Clean(filepath.Join(cleanRoot, filepath.FromSlash(trimmed)))
		}
	}
	cleanTarget, err := filepath.Abs(target)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(cleanRoot, cleanTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return cleanTarget, true
}

func (a *API) handleListDirs(ctx khttp.Context) error {
	root := filepath.Clean(a.cfg.Paths.OutputsDir)
	_ = os.MkdirAll(root, 0o755)
	cleanRoot, _ := filepath.Abs(root)

	current, ok := resolveSafeDir(cleanRoot, ctx.Request().URL.Query().Get("path"))
	if !ok {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "目录超出允许的输出根目录范围"})
	}

	items, err := os.ReadDir(current)
	if err != nil {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "无法读取目录: " + err.Error()})
	}

	entries := make([]dirEntry, 0)
	for _, it := range items {
		if !it.IsDir() {
			continue
		}
		entries = append(entries, dirEntry{
			Name: it.Name(),
			Path: filepath.ToSlash(filepath.Join(current, it.Name())),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	parent := ""
	if current != cleanRoot {
		p := filepath.Dir(current)
		if _, ok := resolveSafeDir(cleanRoot, p); ok {
			parent = filepath.ToSlash(p)
		}
	}

	return writeJSON(ctx, http.StatusOK, map[string]any{
		"root":      filepath.ToSlash(cleanRoot),
		"host_root": a.cfg.Paths.HostOutputRoot,
		"current":   filepath.ToSlash(current),
		"parent":    parent,
		"entries":   entries,
	})
}

type createDirRequest struct {
	Parent string `json:"parent"`
	Name   string `json:"name"`
}

func (a *API) handleCreateDir(ctx khttp.Context) error {
	root := filepath.Clean(a.cfg.Paths.OutputsDir)
	_ = os.MkdirAll(root, 0o755)
	cleanRoot, _ := filepath.Abs(root)

	var req createDirRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "请求 JSON 格式无效"})
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "文件夹名称无效"})
	}

	parent, ok := resolveSafeDir(cleanRoot, req.Parent)
	if !ok {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "父目录超出允许的输出根目录范围"})
	}

	target := filepath.Join(parent, name)
	if _, ok := resolveSafeDir(cleanRoot, target); !ok {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "目标目录超出允许范围"})
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": "创建目录失败: " + err.Error()})
	}

	return writeJSON(ctx, http.StatusCreated, map[string]any{
		"name": name,
		"path": filepath.ToSlash(target),
	})
}
