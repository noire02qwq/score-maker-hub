package service

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/runner"
)

type API struct {
	cfg      *conf.Config
	tasks    data.TaskRepo
	settings data.SettingRepo
	runners  *runner.Client
}

func NewAPI(cfg *conf.Config, tasks data.TaskRepo, settings data.SettingRepo, runners *runner.Client) *API {
	return &API{
		cfg:      cfg,
		tasks:    tasks,
		settings: settings,
		runners:  runners,
	}
}

func (a *API) Register(srv *khttp.Server) {
	r := srv.Route("/api/v1")
	r.GET("/health", a.handleHealth)
	r.GET("/system/capabilities", a.handleCapabilities)
	r.GET("/models/weights", a.handleWeights)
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

func (a *API) handleCapabilities(ctx khttp.Context) error {
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	hfToken := a.cfg.HF.Token
	defaultOut := a.cfg.Paths.DefaultOutputDir
	if kv, err := a.settings.GetAll(rctx); err == nil {
		if v := kv[biz.SettingHFToken]; v != "" {
			hfToken = v
		}
		if v := kv[biz.SettingDefaultOutputDir]; v != "" {
			defaultOut = v
		}
	}
	hfConfigured := hfToken != ""

	bandCaps := a.runners.BandCapabilities(rctx)
	pianoCaps := a.runners.PianoCapabilities(rctx)

	cudaAvailable := bandCaps.Cuda.Available || pianoCaps.Cuda.Available
	cudaSummary := bandCaps.Cuda
	if !bandCaps.Reachable && pianoCaps.Reachable {
		cudaSummary = pianoCaps.Cuda
	} else if !cudaSummary.Available && pianoCaps.Cuda.Available {
		cudaSummary = pianoCaps.Cuda
	}
	if !bandCaps.Reachable && !pianoCaps.Reachable {
		cudaSummary = runner.CudaProbe{
			Available: false,
			Reason:    "尚未连接到 Python 运行时（runtime-band / runtime-piano）",
		}
	}

	models := biz.EvaluateModelAvailability(cudaAvailable, hfConfigured)

	return writeJSON(ctx, http.StatusOK, map[string]any{
		"cuda":                cudaSummary,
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

	hfToken := a.cfg.HF.Token
	if kv, err := a.settings.GetAll(rctx); err == nil {
		if v := kv[biz.SettingHFToken]; v != "" {
			hfToken = v
		}
	}
	weights := biz.InspectWeights(a.cfg.Paths.ModelsDir)
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"models_dir":          a.cfg.Paths.ModelsDir,
		"hf_token_configured": hfToken != "",
		"weights":             weights,
	})
}

func writeJSON(ctx khttp.Context, code int, payload any) error {
	w := ctx.Response()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	return json.NewEncoder(w).Encode(payload)
}
