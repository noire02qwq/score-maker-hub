package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/runner"
)

type API struct {
	cfg       *conf.Config
	tasks     data.TaskRepo
	settings  data.SettingRepo
	runners   *runner.Client
	weights   *biz.WeightsManager
	scheduler *biz.Scheduler
}

func NewAPI(cfg *conf.Config, tasks data.TaskRepo, settings data.SettingRepo, runners *runner.Client) *API {
	api := &API{
		cfg:      cfg,
		tasks:    tasks,
		settings: settings,
		runners:  runners,
		weights:  biz.NewWeightsManager(cfg.Paths.ModelsDir, nil, nil),
	}
	var exec biz.TaskExecutor
	if tasks.Mode() == "memory" || os.Getenv("USE_MOCK_EXECUTOR") == "1" {
		exec = &biz.MockExecutor{StepDelay: 250 * time.Millisecond}
	} else {
		exec = runner.NewRuntimeExecutor(cfg.Runtimes.BandURL, cfg.Runtimes.PianoURL, func(ctx context.Context) (string, string) {
			_, tok, ep, _ := api.loadEffectiveSettings(ctx)
			return tok, ep
		})
	}
	api.scheduler = biz.NewScheduler(tasks, exec, cfg.Paths.OutputsDir)
	return api
}

func (a *API) Scheduler() *biz.Scheduler {
	return a.scheduler
}

func (a *API) Register(srv *khttp.Server) {
	r := srv.Route("/api/v1")
	r.GET("/health", a.handleHealth)
	r.GET("/dashboard", a.handleDashboard)
	r.GET("/system/capabilities", a.handleCapabilities)
	r.POST("/system/cuda/probe", a.handleCudaProbe)
	r.GET("/settings", a.handleGetSettings)
	r.PUT("/settings", a.handleUpdateSettings)
	r.GET("/models/muscriptor/instruments", a.handleMuScriptorInstruments)
	r.GET("/models/weights", a.handleWeights)
	r.POST("/models/weights/download-all", a.handleDownloadAllWeights)
	r.POST("/models/weights/{id}/download", a.handleDownloadWeight)
	r.POST("/models/weights/{id}/cancel", a.handleCancelWeight)
	r.GET("/tasks", a.handleListTasks)
	r.POST("/tasks", a.handleCreateTask)
	r.GET("/tasks/{id}", a.handleGetTask)
	r.PUT("/tasks/{id}", a.handleUpdateTask)
	r.DELETE("/tasks/{id}", a.handleDeleteTask)
	r.POST("/tasks/{id}/start", a.handleStartTask)
	r.POST("/tasks/{id}/stop", a.handleStopTask)
	r.GET("/tasks/{id}/events", a.handleTaskEventsSSE)
	r.GET("/tasks/{id}/artifacts/tree", a.handleArtifactTree)
	r.GET("/tasks/{id}/artifacts/file", a.handleArtifactFile)
	r.GET("/tasks/{id}/artifacts/zip", a.handleArtifactZip)
	r.GET("/fs/dirs", a.handleListDirs)
	r.POST("/fs/mkdir", a.handleCreateDir)
	r.PUT("/queue/reorder", a.handleReorderQueue)
}

func (a *API) handleHealth(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	storageErr := a.tasks.Ping(rctx)
	storageOK := storageErr == nil
	storageMsg := ""
	if storageErr != nil {
		storageMsg = storageErr.Error()
	}

	band := a.runners.BandHealth(rctx)
	piano := a.runners.PianoHealth(rctx)

	return writeJSON(ctx, http.StatusOK, map[string]any{
		"status": "ok",
		"storage": map[string]any{
			"mode":  a.tasks.Mode(),
			"ok":    storageOK,
			"error": storageMsg,
		},
		"runtimes": map[string]any{
			"band":  band,
			"piano": piano,
		},
	})
}

func (a *API) loadEffectiveSettings(ctx context.Context) (theme, hfToken, hfEndpoint, defaultOut string) {
	theme = biz.ThemeNordStage
	hfToken = a.cfg.HF.Token
	hfEndpoint = a.cfg.HF.Endpoint
	defaultOut = a.cfg.Paths.DefaultOutputDir
	if kv, err := a.settings.GetAll(ctx); err == nil {
		if v := kv[biz.SettingTheme]; v != "" {
			theme = biz.NormalizeTheme(v)
		}
		if v, exists := kv[biz.SettingHFToken]; exists {
			hfToken = v
		}
		if v := kv[biz.SettingHFEndpoint]; v != "" {
			hfEndpoint = v
		}
		if v := kv[biz.SettingDefaultOutputDir]; v != "" {
			defaultOut = v
		}
	}
	return theme, hfToken, hfEndpoint, defaultOut
}

func checkDirWritable(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	probe := filepath.Join(dir, ".smh-write-probe")
	if err := os.WriteFile(probe, []byte("ok"), 0o600); err != nil {
		return false
	}
	_ = os.Remove(probe)
	return true
}

func (a *API) loadEffectiveLocale(ctx context.Context) string {
	locale := biz.LocaleZhCN
	if kv, err := a.settings.GetAll(ctx); err == nil {
		if v := kv[biz.SettingLocale]; v != "" {
			locale = biz.NormalizeLocale(v)
		}
	}
	return locale
}

func (a *API) buildSettingsPayload(ctx context.Context) map[string]any {
	theme, hfToken, hfEndpoint, defaultOut := a.loadEffectiveSettings(ctx)
	return map[string]any{
		"theme":               theme,
		"locale":              a.loadEffectiveLocale(ctx),
		"hf_token_configured": hfToken != "",
		"hf_token_masked":     biz.MaskSecret(hfToken),
		"hf_endpoint":         hfEndpoint,
		"default_output_dir":  defaultOut,
		"output_dir_writable": checkDirWritable(defaultOut),
		"host_output_root":    a.cfg.Paths.HostOutputRoot,
		"host_models_root":    a.cfg.Paths.HostModelsRoot,
	}
}

func (a *API) handleGetSettings(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return writeJSON(ctx, http.StatusOK, a.buildSettingsPayload(rctx))
}

type updateSettingsRequest struct {
	Theme            *string `json:"theme"`
	Locale           *string `json:"locale"`
	HFToken          *string `json:"hf_token"`
	ClearHFToken     bool    `json:"clear_hf_token"`
	HFEndpoint       *string `json:"hf_endpoint"`
	DefaultOutputDir *string `json:"default_output_dir"`
}

func (a *API) handleUpdateSettings(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var req updateSettingsRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "请求 JSON 格式无效"})
	}
	if req.Theme != nil {
		if err := a.settings.Set(rctx, biz.SettingTheme, biz.NormalizeTheme(*req.Theme)); err != nil {
			return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
	}
	if req.Locale != nil {
		if err := a.settings.Set(rctx, biz.SettingLocale, biz.NormalizeLocale(*req.Locale)); err != nil {
			return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
	}
	if req.ClearHFToken {
		if err := a.settings.Set(rctx, biz.SettingHFToken, ""); err != nil {
			return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
	} else if req.HFToken != nil {
		trimmed := strings.TrimSpace(*req.HFToken)
		if trimmed != "" {
			if err := a.settings.Set(rctx, biz.SettingHFToken, trimmed); err != nil {
				return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			}
		}
	}
	if req.HFEndpoint != nil {
		ep := strings.TrimRight(strings.TrimSpace(*req.HFEndpoint), "/")
		if ep == "" {
			ep = "https://hf-mirror.com"
		}
		if err := a.settings.Set(rctx, biz.SettingHFEndpoint, ep); err != nil {
			return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
	}
	if req.DefaultOutputDir != nil {
		dir := strings.TrimSpace(*req.DefaultOutputDir)
		if dir != "" {
			if err := a.settings.Set(rctx, biz.SettingDefaultOutputDir, dir); err != nil {
				return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			}
		}
	}

	return writeJSON(ctx, http.StatusOK, a.buildSettingsPayload(rctx))
}

func (a *API) jointCudaProbe(ctx context.Context) (runner.CudaProbe, runner.Capabilities, runner.Capabilities) {
	host := runner.ProbeHostCUDA(ctx)
	bandCaps := a.runners.BandCapabilities(ctx)
	pianoCaps := a.runners.PianoCapabilities(ctx)

	var torch *runner.CudaSide
	if bandCaps.Reachable && bandCaps.Cuda.Torch != nil && bandCaps.Cuda.Torch.Available {
		torch = bandCaps.Cuda.Torch
	} else if pianoCaps.Reachable && pianoCaps.Cuda.Torch != nil && pianoCaps.Cuda.Torch.Available {
		torch = pianoCaps.Cuda.Torch
	} else if bandCaps.Reachable && bandCaps.Cuda.Torch != nil {
		torch = bandCaps.Cuda.Torch
	} else if pianoCaps.Reachable && pianoCaps.Cuda.Torch != nil {
		torch = pianoCaps.Cuda.Torch
	}

	// 若运行时本身返回了更完整的 host 信息（如容器透传 GPU），优先采用
	if (host == nil || !host.Available) && bandCaps.Reachable && bandCaps.Cuda.Host != nil && bandCaps.Cuda.Host.Available {
		host = bandCaps.Cuda.Host
	} else if (host == nil || !host.Available) && pianoCaps.Reachable && pianoCaps.Cuda.Host != nil && pianoCaps.Cuda.Host.Available {
		host = pianoCaps.Cuda.Host
	}

	hostOK := host != nil && host.Available
	torchOK := torch != nil && torch.Available
	available := hostOK && torchOK

	reason := ""
	switch {
	case available:
		reason = ""
	case !hostOK && host != nil && host.Reason != "":
		reason = host.Reason
	case !bandCaps.Reachable && !pianoCaps.Reachable:
		if hostOK {
			reason = "本机已检测到 GPU，但 Python 运行时（runtime-band / runtime-piano）尚未连接，暂时无法校验 PyTorch CUDA"
		} else {
			reason = "尚未检测到本机 GPU 且 Python 运行时未连接"
		}
	case !torchOK && torch != nil && torch.Reason != "":
		reason = torch.Reason
	default:
		reason = "本机驱动或运行时 PyTorch CUDA 校验未通过"
	}

	return runner.CudaProbe{
		Available: available,
		Reason:    reason,
		Host:      host,
		Torch:     torch,
	}, bandCaps, pianoCaps
}

func (a *API) handleCudaProbe(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	probe, bandCaps, pianoCaps := a.jointCudaProbe(rctx)
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"available":      probe.Available,
		"reason":         probe.Reason,
		"host":           probe.Host,
		"torch":          probe.Torch,
		"download_links": runner.CudaDownloadLinks(),
		"runtimes": map[string]any{
			"band":  bandCaps,
			"piano": pianoCaps,
		},
	})
}

func (a *API) handleCapabilities(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, hfToken, _, defaultOut := a.loadEffectiveSettings(rctx)
	hfConfigured := hfToken != ""

	cudaSummary, bandCaps, pianoCaps := a.jointCudaProbe(rctx)
	models := biz.EvaluateModelAvailability(cudaSummary.Available, hfConfigured)

	return writeJSON(ctx, http.StatusOK, map[string]any{
		"cuda":                cudaSummary,
		"download_links":      runner.CudaDownloadLinks(),
		"hf_token_configured": hfConfigured,
		"default_output_dir":  defaultOut,
		"host_output_root":    a.cfg.Paths.HostOutputRoot,
		"host_models_root":    a.cfg.Paths.HostModelsRoot,
		"models":              models,
		"runtimes": map[string]any{
			"band":  bandCaps,
			"piano": pianoCaps,
		},
	})
}

func (a *API) handleWeights(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	_, hfToken, _, _ := a.loadEffectiveSettings(rctx)
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"models_dir":          a.cfg.Paths.ModelsDir,
		"hf_token_configured": hfToken != "",
		"weights":             a.weights.List(),
	})
}

type downloadWeightRequest struct {
	Source string `json:"source"`
}

func (a *API) handleDownloadWeight(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	id := ctx.Vars().Get("id")
	var req downloadWeightRequest
	if ctx.Request().Body != nil {
		_ = json.NewDecoder(ctx.Request().Body).Decode(&req)
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "hf-mirror"
	}

	_, hfToken, _, _ := a.loadEffectiveSettings(rctx)
	err := a.weights.StartDownload(id, source, hfToken)
	switch {
	case err == nil:
		return writeJSON(ctx, http.StatusAccepted, map[string]any{
			"id":      id,
			"started": true,
			"source":  source,
		})
	case errors.Is(err, biz.ErrWeightNotFound):
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "未知的模型权重 ID"})
	case errors.Is(err, biz.ErrHFTokenRequired):
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "下载 MuScriptor 权重前需先在设置页配置 Hugging Face Token"})
	case errors.Is(err, biz.ErrAlreadyDownloading):
		return writeJSON(ctx, http.StatusConflict, map[string]any{"error": "该权重正在下载中"})
	case errors.Is(err, biz.ErrWeightBuiltin):
		return writeJSON(ctx, http.StatusBadRequest, map[string]any{"error": "该模型权重随包内置，无需单独下载"})
	default:
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
}

func (a *API) handleCancelWeight(ctx khttp.Context) error {
	id := ctx.Vars().Get("id")
	cancelled := a.weights.Cancel(id)
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"id":        id,
		"cancelled": cancelled,
	})
}

func (a *API) handleDownloadAllWeights(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var req downloadWeightRequest
	if ctx.Request().Body != nil {
		_ = json.NewDecoder(ctx.Request().Body).Decode(&req)
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "hf-mirror"
	}

	_, hfToken, _, _ := a.loadEffectiveSettings(rctx)
	started, skipped := a.weights.StartDownloadAll(source, hfToken)
	return writeJSON(ctx, http.StatusAccepted, map[string]any{
		"source":  source,
		"started": started,
		"skipped": skipped,
	})
}

func writeJSON(ctx khttp.Context, code int, payload any) error {
	w := ctx.Response()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	return json.NewEncoder(w).Encode(payload)
}
