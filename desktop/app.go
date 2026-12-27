package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/runner"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/server"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/service"
)

const AppVersion = "0.2.0"

type DesktopInfo struct {
	Version    string `json:"version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	InstallDir string `json:"install_dir"`
	DataRoot   string `json:"data_root"`
	DataDir    string `json:"data_dir"`
	ModelsDir  string `json:"models_dir"`
	OutputsDir string `json:"outputs_dir"`
	SQLitePath string `json:"sqlite_path"`
	ApiBase    string `json:"api_base"`
	SetupExe   string `json:"setup_exe"`
	SetupFound bool   `json:"setup_found"`
}

type DiagnosticItem struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Status   string `json:"status"` // ok | missing | optional
	Detail   string `json:"detail"`
	Path     string `json:"path,omitempty"`
	Required bool   `json:"required"`
}

type DiagnosticsReport struct {
	OS            string           `json:"os"`
	Arch          string           `json:"arch"`
	InstallDir    string           `json:"install_dir"`
	DataRoot      string           `json:"data_root"`
	NvidiaPresent bool             `json:"nvidia_present"`
	Items         []DiagnosticItem `json:"items"`
	AllRequiredOK bool             `json:"all_required_ok"`
	CheckedAt     string           `json:"checked_at"`
}

type RepairResult struct {
	OK      bool   `json:"ok"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

type App struct {
	ctx        context.Context
	mu         sync.RWMutex
	paths      DesktopPaths
	apiBase    string
	listener   net.Listener
	httpSrv    *khttp.Server
	store      *data.SQLiteStore
	api        *service.API
	supervisor *RuntimeSupervisor
}

func NewApp(paths DesktopPaths) *App {
	return &App{
		paths: paths,
	}
}

func NewDefaultApp() *App {
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	homeDir, _ := os.UserHomeDir()
	paths := ResolveDesktopPaths(
		runtime.GOOS,
		exeDir,
		homeDir,
		os.Getenv("XDG_DATA_HOME"),
		os.Getenv("SMH_INSTALL_DIR"),
		os.Getenv("SMH_DATA_ROOT"),
	)
	return NewApp(paths)
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if err := a.StartBackend(ctx, "127.0.0.1:0"); err != nil {
		log.Printf("[desktop] failed to start embedded backend: %v", err)
	}
	if a.supervisor != nil {
		a.supervisor.Start()
	}
}

func (a *App) Shutdown(ctx context.Context) {
	a.mu.Lock()
	sup := a.supervisor
	api := a.api
	srv := a.httpSrv
	st := a.store
	ln := a.listener
	a.supervisor = nil
	a.api = nil
	a.httpSrv = nil
	a.store = nil
	a.listener = nil
	a.mu.Unlock()

	if sup != nil {
		sup.Stop()
	}
	if api != nil {
		api.Scheduler().Close()
	}
	if srv != nil {
		sctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_ = srv.Stop(sctx)
		cancel()
	}
	if ln != nil {
		_ = ln.Close()
	}
	if st != nil {
		_ = st.Close()
	}
}

func (a *App) StartBackend(ctx context.Context, listenAddr string) error {
	for _, dir := range []string{a.paths.DataDir, a.paths.UploadsDir, a.paths.OutputsDir, a.paths.ModelsDir, a.paths.VenvsDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", dir, err)
		}
	}

	cfg, err := conf.Load(a.paths.ConfigPath)
	if err != nil {
		cfg = conf.Default()
	}
	cfg.Storage.Mode = "sqlite"
	cfg.Storage.SQLitePath = a.paths.SQLitePath
	cfg.Paths.DataDir = a.paths.DataDir
	cfg.Paths.UploadsDir = a.paths.UploadsDir
	cfg.Paths.OutputsDir = a.paths.OutputsDir
	cfg.Paths.ModelsDir = a.paths.ModelsDir
	cfg.Paths.DefaultOutputDir = a.paths.OutputsDir
	cfg.Paths.HostOutputRoot = a.paths.OutputsDir
	cfg.Paths.HostModelsRoot = a.paths.ModelsDir
	if cfg.Runtimes.BandURL == "" {
		cfg.Runtimes.BandURL = "http://127.0.0.1:24201"
	}
	if cfg.Runtimes.PianoURL == "" {
		cfg.Runtimes.PianoURL = "http://127.0.0.1:24202"
	}

	st, err := data.NewSQLiteStore(cfg.Storage.SQLitePath)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}
	mctx, mcancel := context.WithTimeout(ctx, 30*time.Second)
	if err := data.RunMigrations(mctx, st.DB(), "sqlite3"); err != nil {
		mcancel()
		_ = st.Close()
		return fmt.Errorf("migrate sqlite: %w", err)
	}
	mcancel()

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		_ = st.Close()
		return fmt.Errorf("listen %s: %w", listenAddr, err)
	}
	cfg.Server.HTTPAddr = ln.Addr().String()

	runners := runner.NewClient(cfg.Runtimes.BandURL, cfg.Runtimes.PianoURL)
	api := service.NewAPI(cfg, st, st, runners)
	rctx, rcancel := context.WithTimeout(ctx, 5*time.Second)
	_, _ = api.Scheduler().Recover(rctx)
	rcancel()

	httpSrv := server.NewHTTPServer(cfg, api)
	sup := NewRuntimeSupervisor(a.paths, cfg.Runtimes.BandURL, cfg.Runtimes.PianoURL)

	a.mu.Lock()
	a.store = st
	a.api = api
	a.httpSrv = httpSrv
	a.listener = ln
	a.supervisor = sup
	a.apiBase = "http://" + ln.Addr().String()
	a.mu.Unlock()

	go func() {
		if err := httpSrv.Serve(ln); err != nil {
			log.Printf("[desktop] embedded backend stopped: %v", err)
		}
	}()
	return nil
}

// GetApiBase is bound to frontend window.go.main.App.GetApiBase().
func (a *App) GetApiBase() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.apiBase
}

// SelectDirectory opens the OS native directory dialog.
func (a *App) SelectDirectory(defaultPath string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("desktop runtime not initialized")
	}
	opts := wailsruntime.OpenDialogOptions{
		Title:            "Select Directory",
		DefaultDirectory: defaultPath,
	}
	return wailsruntime.OpenDirectoryDialog(a.ctx, opts)
}

// OpenInFileManager opens a local directory in Explorer / Finder / xdg-open.
func (a *App) OpenInFileManager(targetPath string) error {
	clean := strings.TrimSpace(targetPath)
	if clean == "" {
		clean = a.paths.DataDir
	}
	_ = os.MkdirAll(clean, 0o755)
	return openPathInOS(clean)
}

// GetDesktopInfo returns current desktop paths and version metadata.
func (a *App) GetDesktopInfo() DesktopInfo {
	_, err := os.Stat(a.paths.SetupExe)
	return DesktopInfo{
		Version:    AppVersion,
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		InstallDir: a.paths.InstallDir,
		DataRoot:   a.paths.DataRoot,
		DataDir:    a.paths.DataDir,
		ModelsDir:  a.paths.ModelsDir,
		OutputsDir: a.paths.OutputsDir,
		SQLitePath: a.paths.SQLitePath,
		ApiBase:    a.GetApiBase(),
		SetupExe:   a.paths.SetupExe,
		SetupFound: err == nil,
	}
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

// RunDiagnostics checks non-CUDA dependencies and isolated Python venvs.
func (a *App) RunDiagnostics() DiagnosticsReport {
	items := []DiagnosticItem{}

	// Read-only GPU probe
	nvidiaOK := false
	if _, err := exec.LookPath("nvidia-smi"); err == nil {
		nvidiaOK = exec.Command("nvidia-smi", "-L").Run() == nil
	}

	// ffmpeg
	ffmpegPath := ""
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		ffmpegPath = p
	} else {
		for _, cand := range []string{
			filepath.Join(a.paths.ToolsDir, "ffmpeg", "ffmpeg.exe"),
			filepath.Join(a.paths.ToolsDir, "ffmpeg", "bin", "ffmpeg.exe"),
			filepath.Join(a.paths.ToolsDir, "ffmpeg", "ffmpeg"),
		} {
			if fileExists(cand) {
				ffmpegPath = cand
				break
			}
		}
	}
	items = append(items, DiagnosticItem{
		ID:       "ffmpeg",
		Label:    "ffmpeg",
		Status:   statusIf(ffmpegPath != "", "ok", "missing"),
		Detail:   valueOr(ffmpegPath, "not found"),
		Path:     ffmpegPath,
		Required: true,
	})

	// uv
	uvPath := ""
	if p, err := exec.LookPath("uv"); err == nil {
		uvPath = p
	} else {
		for _, cand := range []string{
			filepath.Join(a.paths.ToolsDir, "uv", "uv.exe"),
			filepath.Join(a.paths.ToolsDir, "uv", "uv"),
		} {
			if fileExists(cand) {
				uvPath = cand
				break
			}
		}
	}
	items = append(items, DiagnosticItem{
		ID:       "uv",
		Label:    "uv (Python Manager)",
		Status:   statusIf(uvPath != "", "ok", "missing"),
		Detail:   valueOr(uvPath, "not found"),
		Path:     uvPath,
		Required: true,
	})

	// 5 isolated Python venvs
	for _, venv := range []string{"band", "piano-host", "duet-transkun", "bytedance", "aria"} {
		found := ""
		for _, cand := range []string{
			filepath.Join(a.paths.VenvsDir, venv, "Scripts", "python.exe"),
			filepath.Join(a.paths.VenvsDir, venv, "bin", "python"),
		} {
			if fileExists(cand) {
				found = cand
				break
			}
		}
		items = append(items, DiagnosticItem{
			ID:       "venv-" + venv,
			Label:    "Python venv: " + venv,
			Status:   statusIf(found != "", "ok", "missing"),
			Detail:   valueOr(found, "not installed"),
			Path:     found,
			Required: true,
		})
	}

	// Optional MuseScore 4
	msPath, msErr := exec.LookPath("musescore4")
	if msErr != nil {
		msPath, _ = exec.LookPath("mscore")
	}
	items = append(items, DiagnosticItem{
		ID:       "musescore",
		Label:    "MuseScore 4 (Optional PDF)",
		Status:   statusIf(msPath != "", "ok", "optional"),
		Detail:   valueOr(msPath, "optional (not installed)"),
		Path:     msPath,
		Required: false,
	})

	allOK := true
	for _, it := range items {
		if it.Required && it.Status != "ok" {
			allOK = false
			break
		}
	}

	// Also allow smh-setup --json to augment/confirm when present
	if fileExists(a.paths.SetupExe) {
		out, err := exec.Command(a.paths.SetupExe, "check", "--json", "--install-dir", a.paths.InstallDir, "--data-root", a.paths.DataRoot).Output()
		if err == nil {
			var parsed DiagnosticsReport
			if json.Unmarshal(out, &parsed) == nil && len(parsed.Items) > 0 {
				return parsed
			}
		}
	}

	return DiagnosticsReport{
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		InstallDir:    a.paths.InstallDir,
		DataRoot:      a.paths.DataRoot,
		NvidiaPresent: nvidiaOK,
		Items:         items,
		AllRequiredOK: allOK,
		CheckedAt:     time.Now().UTC().Format(time.RFC3339),
	}
}

// RunRepair invokes smh-setup repair with user-selected torch backend and mirror.
func (a *App) RunRepair(torchBackend, mirror string) RepairResult {
	if !fileExists(a.paths.SetupExe) {
		return RepairResult{
			OK:    false,
			Error: fmt.Sprintf("smh-setup not found at %s", a.paths.SetupExe),
		}
	}
	if strings.TrimSpace(torchBackend) == "" {
		torchBackend = "auto"
	}
	if strings.TrimSpace(mirror) == "" {
		mirror = "cn"
	}
	cmd := exec.Command(
		a.paths.SetupExe,
		"repair",
		"--install-dir", a.paths.InstallDir,
		"--data-root", a.paths.DataRoot,
		"--torch-backend", torchBackend,
		"--mirror", mirror,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return RepairResult{
			OK:     false,
			Output: string(out),
			Error:  err.Error(),
		}
	}
	if a.supervisor != nil {
		a.supervisor.Stop()
		a.supervisor.Start()
	}
	return RepairResult{
		OK:     true,
		Output: string(out),
	}
}

func statusIf(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func valueOr(val, fallback string) string {
	if val != "" {
		return val
	}
	return fallback
}
