package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type DepStatus struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Status   string `json:"status"` // ok | missing | optional
	Detail   string `json:"detail"`
	Path     string `json:"path,omitempty"`
	Required bool   `json:"required"`
}

type DiagnosticsReport struct {
	OS            string      `json:"os"`
	Arch          string      `json:"arch"`
	Distro        DistroInfo  `json:"distro"`
	InstallDir    string      `json:"install_dir"`
	DataRoot      string      `json:"data_root"`
	NvidiaPresent bool        `json:"nvidia_present"`
	TorchBackend  string      `json:"torch_backend"`
	Items         []DepStatus `json:"items"`
	AllRequiredOK bool        `json:"all_required_ok"`
	CheckedAt     string      `json:"checked_at"`
}

type InstallOptions struct {
	TorchBackend string
	Mirror       string // cn | global
	SkipVenvs    bool
	JSONOutput   bool
	DryRun       bool
}

type PlanStep struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Command     string   `json:"command,omitempty"`
	Args        []string `json:"args,omitempty"`
	Env         []string `json:"env,omitempty"`
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func findInToolsOrPath(layout Layout, names []string, subPaths []string) string {
	// Prefer bundled tools under ResourceDir/tools, then DataRoot/tools, then system PATH.
	for _, root := range []string{layout.ResourceDir, layout.DataRoot} {
		if root == "" {
			continue
		}
		for _, sp := range subPaths {
			cand := filepath.Join(root, "tools", filepath.FromSlash(sp))
			if fileExists(cand) {
				return cand
			}
		}
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

func findVenvPython(layout Layout, name string) string {
	for _, rel := range []string{"Scripts/python.exe", "bin/python"} {
		cand := filepath.Join(layout.VenvsDir, name, filepath.FromSlash(rel))
		if fileExists(cand) {
			return cand
		}
	}
	return ""
}

// CheckDependencies inspects required non-CUDA dependencies and 5 isolated Python venvs.
func CheckDependencies(host HostInfo, layout Layout) DiagnosticsReport {
	items := []DepStatus{}

	// WebView runtime
	if host.OS == "darwin" {
		items = append(items, DepStatus{
			ID: "webview", Label: "WKWebView (System)", Status: "ok", Detail: "built into macOS", Required: true,
		})
	} else if host.OS == "windows" {
		items = append(items, DepStatus{
			ID: "webview", Label: "WebView2 Runtime", Status: "optional", Detail: "verified by installer/OS", Required: false,
		})
	} else {
		items = append(items, DepStatus{
			ID: "webview", Label: "WebKitGTK", Status: "optional", Detail: "declared as package dependency (.deb/.rpm)", Required: false,
		})
	}

	// ffmpeg
	ff := findInToolsOrPath(layout, []string{"ffmpeg"}, []string{"ffmpeg/ffmpeg.exe", "ffmpeg/bin/ffmpeg.exe", "ffmpeg/ffmpeg"})
	items = append(items, DepStatus{
		ID: "ffmpeg", Label: "ffmpeg", Status: statusFlag(ff != ""), Detail: orDefault(ff, "not found"), Path: ff, Required: true,
	})

	// git (optional: DuET & Aria-AMT install from GitHub zipballs without git)
	gt := findInToolsOrPath(layout, []string{"git"}, []string{"git/cmd/git.exe", "git/bin/git.exe", "git/bin/git"})
	gitStatus := "optional"
	if gt != "" {
		gitStatus = "ok"
	}
	items = append(items, DepStatus{
		ID: "git", Label: "git (Optional)", Status: gitStatus, Detail: orDefault(gt, "optional (not needed for zipball installs)"), Path: gt, Required: false,
	})

	// uv
	uv := findInToolsOrPath(layout, []string{"uv"}, []string{"uv/uv.exe", "uv/uv"})
	items = append(items, DepStatus{
		ID: "uv", Label: "uv (Python Manager)", Status: statusFlag(uv != ""), Detail: orDefault(uv, "not found"), Path: uv, Required: true,
	})

	// 5 isolated Python venvs
	for _, venv := range []string{"band", "piano-host", "duet-transkun", "bytedance", "aria"} {
		py := findVenvPython(layout, venv)
		items = append(items, DepStatus{
			ID: "venv-" + venv, Label: "Python venv: " + venv, Status: statusFlag(py != ""), Detail: orDefault(py, "not installed"), Path: py, Required: true,
		})
	}

	// Optional MuseScore 4 (GPL-3.0, never bundled)
	ms := findInToolsOrPath(layout, []string{"musescore4", "mscore"}, nil)
	msStatus := "optional"
	if ms != "" {
		msStatus = "ok"
	}
	items = append(items, DepStatus{
		ID: "musescore", Label: "MuseScore 4 (Optional PDF)", Status: msStatus, Detail: orDefault(ms, "optional (not installed)"), Path: ms, Required: false,
	})

	allOK := true
	for _, it := range items {
		if it.Required && it.Status != "ok" {
			allOK = false
			break
		}
	}

	return DiagnosticsReport{
		OS:            host.OS,
		Arch:          host.Arch,
		Distro:        host.Distro,
		InstallDir:    layout.InstallDir,
		DataRoot:      layout.DataRoot,
		NvidiaPresent: host.NvidiaPresent,
		TorchBackend:  RecommendTorchBackend(host.OS, host.NvidiaPresent, "auto"),
		Items:         items,
		AllRequiredOK: allOK,
		CheckedAt:     time.Now().UTC().Format(time.RFC3339),
	}
}

func pipIndexForMirror(mirror string) string {
	if strings.EqualFold(mirror, "global") {
		return "https://pypi.org/simple"
	}
	return "https://pypi.tuna.tsinghua.edu.cn/simple"
}

func torchIndexForBackend(backend string) string {
	switch backend {
	case "cu126":
		return "https://download.pytorch.org/whl/cu126"
	case "cpu":
		return "https://download.pytorch.org/whl/cpu"
	default:
		return "https://pypi.org/simple"
	}
}

// BuildInstallPlan creates an ordered, idempotent, non-CUDA dependency installation plan.
func BuildInstallPlan(host HostInfo, layout Layout, opts InstallOptions) []PlanStep {
	steps := []PlanStep{}
	pipIdx := pipIndexForMirror(opts.Mirror)
	backend := RecommendTorchBackend(host.OS, host.NvidiaPresent, opts.TorchBackend)
	torchIdx := torchIndexForBackend(backend)

	// On Linux, ensure system deps note (normally handled by .deb/.rpm Depends/Requires)
	if host.OS == "linux" && host.Distro.Family == "debian" {
		steps = append(steps, PlanStep{
			ID:          "linux-system-deps-debian",
			Description: "Ensure Debian/Ubuntu system libraries (webkit2gtk, gtk3, ffmpeg, libsndfile1, git)",
			Command:     "apt-get",
			Args:        []string{"install", "-y", "--no-install-recommends", "libgtk-3-0", "ffmpeg", "libsndfile1", "git"},
		})
	} else if host.OS == "linux" && host.Distro.Family == "fedora" {
		steps = append(steps, PlanStep{
			ID:          "linux-system-deps-fedora",
			Description: "Ensure Fedora/RHEL system libraries (webkit2gtk4.1, gtk3, ffmpeg-free, libsndfile, git)",
			Command:     "dnf",
			Args:        []string{"install", "-y", "webkit2gtk4.1", "gtk3", "ffmpeg-free", "libsndfile", "git"},
		})
	}

	if opts.SkipVenvs {
		return steps
	}

	uvBin := findInToolsOrPath(layout, []string{"uv"}, []string{"uv/uv.exe", "uv/uv"})
	if uvBin == "" {
		uvBin = "uv"
	}
	uvCacheDir := filepath.Join(layout.CacheDir, "uv")
	pipCacheDir := filepath.Join(layout.CacheDir, "pip")
	uvToolDir := filepath.Join(layout.RuntimeEnv, "uv-tools")
	baseEnv := []string{
		"UV_PYTHON_INSTALL_DIR=" + layout.PythonDir,
		"UV_PYTHON_BIN_DIR=" + layout.PythonBinDir,
		"UV_CACHE_DIR=" + uvCacheDir,
		"UV_TOOL_DIR=" + uvToolDir,
		"UV_TOOL_BIN_DIR=" + layout.PythonBinDir,
		"PIP_CACHE_DIR=" + pipCacheDir,
		"TMP=" + layout.TmpDir,
		"TEMP=" + layout.TmpDir,
		"UV_LINK_MODE=copy",
	}

	// Install managed Python 3.12 (default python/python3 shim) and 3.11 into runtime-env/python & runtime-env/bin
	steps = append(steps, PlanStep{
		ID:          "uv-python-install-312",
		Description: "Install Python 3.12 via uv into custom runtime-env directory",
		Command:     uvBin,
		Args:        []string{"python", "install", "3.12", "--default", "--install-dir", layout.PythonDir, "--cache-dir", uvCacheDir},
		Env:         baseEnv,
	})
	steps = append(steps, PlanStep{
		ID:          "uv-python-install-311",
		Description: "Install Python 3.11 via uv into custom runtime-env directory",
		Command:     uvBin,
		Args:        []string{"python", "install", "3.11", "--install-dir", layout.PythonDir, "--cache-dir", uvCacheDir},
		Env:         baseEnv,
	})

	venvDefs := []struct {
		name     string
		pyVer    string
		packages []string
		torch    bool
	}{
		{
			name:     "band",
			pyVer:    "3.12",
			packages: []string{"fastapi>=0.115,<1", "uvicorn[standard]>=0.34,<1", "muscriptor==0.4.0"},
			torch:    true,
		},
		{
			name:     "piano-host",
			pyVer:    "3.11",
			packages: []string{"fastapi>=0.115,<1", "uvicorn[standard]>=0.34,<1"},
			torch:    false,
		},
		{
			name:     "duet-transkun",
			pyVer:    "3.11",
			packages: []string{"transkun==2.0.1", "mido>=1.3,<2", "safetensors>=0.4,<1", "huggingface-hub>=0.25,<2", "pandas>=2,<4", "scipy>=1.11,<2", "numpy>=1.26,<3", "https://github.com/wei-zeng98/DuET/archive/refs/heads/main.zip"},
			torch:    true,
		},
		{
			name:     "bytedance",
			pyVer:    "3.11",
			packages: []string{"numpy<2.0", "librosa>=0.10,<0.11", "torchlibrosa>=0.1.0", "piano-transcription-inference>=0.0.6", "mido>=1.3,<2", "soundfile>=0.12"},
			torch:    true,
		},
		{
			name:     "aria",
			pyVer:    "3.11",
			packages: []string{"safetensors>=0.4,<1", "mido>=1.3,<2", "numpy>=1.26,<3", "https://github.com/EleutherAI/aria-amt/archive/refs/heads/main.zip"},
			torch:    true,
		},
	}

	for _, vd := range venvDefs {
		venvDir := filepath.Join(layout.VenvsDir, vd.name)
		pyExe := filepath.Join(venvDir, "bin", "python")
		if host.OS == "windows" {
			pyExe = filepath.Join(venvDir, "Scripts", "python.exe")
		}
		steps = append(steps, PlanStep{
			ID:          "venv-create-" + vd.name,
			Description: fmt.Sprintf("Create isolated Python %s venv: %s", vd.pyVer, vd.name),
			Command:     uvBin,
			Args:        []string{"venv", "--python", vd.pyVer, "--cache-dir", uvCacheDir, venvDir},
			Env:         baseEnv,
		})
		if vd.torch {
			tArgs := []string{"pip", "install", "--python", pyExe, "--cache-dir", uvCacheDir, "--index-url", torchIdx, "--extra-index-url", pipIdx, "--index-strategy", "unsafe-best-match", "torch>=2.5,<3", "torchaudio>=2.5,<3"}
			if vd.name == "bytedance" {
				tArgs = append(tArgs, "numpy<2.0")
			}
			steps = append(steps, PlanStep{
				ID:          "venv-torch-" + vd.name,
				Description: fmt.Sprintf("Install PyTorch (%s) into %s", backend, vd.name),
				Command:     uvBin,
				Args:        tArgs,
				Env:         baseEnv,
			})
		}
		pArgs := []string{"pip", "install", "--python", pyExe, "--cache-dir", uvCacheDir, "--index-url", pipIdx}
		if vd.torch {
			pArgs = append(pArgs, "--extra-index-url", torchIdx, "--index-strategy", "unsafe-best-match")
		}
		pArgs = append(pArgs, vd.packages...)
		steps = append(steps, PlanStep{
			ID:          "venv-pkgs-" + vd.name,
			Description: fmt.Sprintf("Install packages into %s", vd.name),
			Command:     uvBin,
			Args:        pArgs,
			Env:         baseEnv,
		})
	}

	return steps
}

func emitProgress(out io.Writer, jsonMode bool, stepID, status, msg string) {
	if jsonMode {
		b, _ := json.Marshal(map[string]string{
			"step":    stepID,
			"status":  status,
			"message": msg,
		})
		fmt.Fprintln(out, string(b))
		return
	}
	fmt.Fprintf(out, "[%s] %s: %s\n", status, stepID, msg)
}

// mergeEnv replaces matching keys (case-insensitive) so TMP/TEMP/UV_* overrides win cleanly.
func mergeEnv(base, overrides []string) []string {
	overrideKeys := map[string]bool{}
	for _, kv := range overrides {
		if idx := strings.IndexByte(kv, '='); idx > 0 {
			overrideKeys[strings.ToUpper(kv[:idx])] = true
		}
	}
	out := make([]string, 0, len(base)+len(overrides))
	for _, kv := range base {
		if idx := strings.IndexByte(kv, '='); idx > 0 && overrideKeys[strings.ToUpper(kv[:idx])] {
			continue
		}
		out = append(out, kv)
	}
	return append(out, overrides...)
}

func ExecutePlan(out io.Writer, steps []PlanStep, opts InstallOptions) error {
	for _, st := range steps {
		emitProgress(out, opts.JSONOutput, st.ID, "start", st.Description)
		if opts.DryRun || st.Command == "" {
			emitProgress(out, opts.JSONOutput, st.ID, "dry-run", st.Command+" "+strings.Join(st.Args, " "))
			continue
		}
		for _, kv := range st.Env {
			if idx := strings.IndexByte(kv, '='); idx > 0 {
				k := kv[:idx]
				v := kv[idx+1:]
				switch k {
				case "UV_PYTHON_INSTALL_DIR", "UV_PYTHON_BIN_DIR", "UV_CACHE_DIR", "UV_TOOL_DIR", "UV_TOOL_BIN_DIR", "PIP_CACHE_DIR", "TMP", "TEMP":
					if v != "" {
						_ = os.MkdirAll(v, 0o755)
					}
				}
			}
		}
		cmd := exec.Command(st.Command, st.Args...)
		cmd.Env = mergeEnv(os.Environ(), st.Env)
		if !opts.JSONOutput {
			cmd.Stdout = out
			cmd.Stderr = out
		}
		if err := cmd.Run(); err != nil {
			emitProgress(out, opts.JSONOutput, st.ID, "error", err.Error())
			return fmt.Errorf("step %s failed: %w", st.ID, err)
		}
		emitProgress(out, opts.JSONOutput, st.ID, "done", st.Description)
	}
	return nil
}

func statusFlag(ok bool) string {
	if ok {
		return "ok"
	}
	return "missing"
}

func orDefault(v, d string) string {
	if v != "" {
		return v
	}
	return d
}
