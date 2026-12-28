package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type DistroInfo struct {
	Family string `json:"family"` // debian | fedora | other | ""
	ID     string `json:"id"`
	Name   string `json:"name"`
}

type HostInfo struct {
	OS            string     `json:"os"`
	Arch          string     `json:"arch"`
	Distro        DistroInfo `json:"distro"`
	NvidiaPresent bool       `json:"nvidia_present"`
	NvidiaDetail  string     `json:"nvidia_detail,omitempty"`
}

type Layout struct {
	OS          string `json:"os"`
	InstallDir  string `json:"install_dir"`
	ResourceDir string `json:"resource_dir"`
	DataRoot    string `json:"data_root"`
	DataDir     string `json:"data_dir"`
	UploadsDir  string `json:"uploads_dir"`
	OutputsDir  string `json:"outputs_dir"`
	ModelsDir   string `json:"models_dir"`
	SQLitePath  string `json:"sqlite_path"`
	RuntimeEnv   string `json:"runtime_env"`
	PythonDir    string `json:"python_dir"`
	PythonBinDir string `json:"python_bin_dir"`
	VenvsDir     string `json:"venvs_dir"`
	CacheDir     string `json:"cache_dir"`
	TmpDir       string `json:"tmp_dir"`
	ToolsDir     string `json:"tools_dir"`
	ConfigPath   string `json:"config_path"`
}

// ParseOSRelease parses Linux /etc/os-release content and maps to "debian" or "fedora" family.
func ParseOSRelease(content string) DistroInfo {
	vals := map[string]string{}
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		k := strings.ToUpper(strings.TrimSpace(line[:idx]))
		v := strings.Trim(strings.TrimSpace(line[idx+1:]), `"'`)
		vals[k] = v
	}
	id := strings.ToLower(vals["ID"])
	idLike := strings.ToLower(vals["ID_LIKE"])
	name := vals["PRETTY_NAME"]
	if name == "" {
		name = vals["NAME"]
	}

	family := "other"
	combined := id + " " + idLike
	switch {
	case strings.Contains(combined, "debian") || strings.Contains(combined, "ubuntu") || strings.Contains(combined, "linuxmint") || strings.Contains(combined, "pop"):
		family = "debian"
	case strings.Contains(combined, "fedora") || strings.Contains(combined, "rhel") || strings.Contains(combined, "centos") || strings.Contains(combined, "rocky") || strings.Contains(combined, "alma"):
		family = "fedora"
	}
	return DistroInfo{
		Family: family,
		ID:     id,
		Name:   name,
	}
}

// DetectHost gathers read-only OS/distro/GPU facts. It NEVER installs drivers or CUDA.
func DetectHost() HostInfo {
	info := HostInfo{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}
	if runtime.GOOS == "linux" {
		if raw, err := os.ReadFile("/etc/os-release"); err == nil {
			info.Distro = ParseOSRelease(string(raw))
		}
	}
	if runtime.GOOS != "darwin" {
		if _, err := exec.LookPath("nvidia-smi"); err == nil {
			out, err := exec.Command("nvidia-smi", "--query-gpu=name,driver_version", "--format=csv,noheader").Output()
			if err == nil && strings.TrimSpace(string(out)) != "" {
				info.NvidiaPresent = true
				info.NvidiaDetail = strings.TrimSpace(strings.Split(string(out), "\n")[0])
			}
		}
	}
	return info
}

// ResolveLayout returns installation and writable data paths.
// Windows keeps everything self-contained inside the user-chosen InstallDir.
// macOS and Linux use system default install paths and user-writable data directories.
func ResolveLayout(goos, installDir, dataRoot, homeDir, xdgDataHome string) Layout {
	return ResolveLayoutWithRuntimeEnv(goos, installDir, dataRoot, "", homeDir, xdgDataHome)
}

// ResolveLayoutWithRuntimeEnv resolves paths while allowing an explicit custom runtime-env directory
// for Python 3.11/3.12, bin shims, isolated venvs, caches, and temp files.
func ResolveLayoutWithRuntimeEnv(goos, installDir, dataRoot, runtimeEnvDir, homeDir, xdgDataHome string) Layout {
	osName := strings.ToLower(strings.TrimSpace(goos))
	var inst, res, root string

	switch osName {
	case "windows":
		if strings.TrimSpace(installDir) != "" {
			inst = filepath.Clean(installDir)
		} else {
			inst = filepath.Join(homeDir, "AppData", "Local", "ScoreMakerHub")
		}
		res = inst
		if strings.TrimSpace(dataRoot) != "" {
			root = filepath.Clean(dataRoot)
		} else {
			root = inst
		}
	case "darwin":
		if strings.TrimSpace(installDir) != "" {
			inst = filepath.Clean(installDir)
		} else {
			inst = "/Applications/ScoreMakerHub.app"
		}
		res = filepath.Join(inst, "Contents", "Resources")
		if strings.TrimSpace(dataRoot) != "" {
			root = filepath.Clean(dataRoot)
		} else {
			root = filepath.Join(homeDir, "Library", "Application Support", "ScoreMakerHub")
		}
	default:
		if strings.TrimSpace(installDir) != "" {
			inst = filepath.Clean(installDir)
		} else {
			inst = "/opt/score-maker-hub"
		}
		res = inst
		if strings.TrimSpace(dataRoot) != "" {
			root = filepath.Clean(dataRoot)
		} else if strings.TrimSpace(xdgDataHome) != "" {
			root = filepath.Join(xdgDataHome, "score-maker-hub")
		} else {
			root = filepath.Join(homeDir, ".local", "share", "score-maker-hub")
		}
	}

	dataDir := filepath.Join(root, "data")
	rtEnv := filepath.Join(root, "runtime-env")
	if strings.TrimSpace(runtimeEnvDir) != "" {
		rtEnv = filepath.Clean(runtimeEnvDir)
	}
	return Layout{
		OS:           osName,
		InstallDir:   inst,
		ResourceDir:  res,
		DataRoot:     root,
		DataDir:      dataDir,
		UploadsDir:   filepath.Join(dataDir, "uploads"),
		OutputsDir:   filepath.Join(dataDir, "outputs"),
		ModelsDir:    filepath.Join(dataDir, "models"),
		SQLitePath:   filepath.Join(dataDir, "score_maker_hub.db"),
		RuntimeEnv:   rtEnv,
		PythonDir:    filepath.Join(rtEnv, "python"),
		PythonBinDir: filepath.Join(rtEnv, "bin"),
		VenvsDir:     filepath.Join(rtEnv, "venvs"),
		CacheDir:     filepath.Join(rtEnv, "cache"),
		TmpDir:       filepath.Join(rtEnv, "tmp"),
		ToolsDir:     filepath.Join(root, "tools"),
		ConfigPath:   filepath.Join(root, "config.yaml"),
	}
}

// RecommendTorchBackend selects PyTorch wheel flavor from read-only GPU facts (never installs CUDA).
func RecommendTorchBackend(goos string, hasNvidia bool, override string) string {
	ov := strings.ToLower(strings.TrimSpace(override))
	switch ov {
	case "cpu", "cu126", "mps":
		return ov
	}
	if strings.EqualFold(goos, "darwin") {
		return "mps"
	}
	if hasNvidia {
		return "cu126"
	}
	return "cpu"
}
