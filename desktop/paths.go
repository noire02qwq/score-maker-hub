package main

import (
	"path/filepath"
	"strings"
)

// DesktopPaths holds resolved runtime/data/tool paths for Windows, macOS, and Linux.
type DesktopPaths struct {
	OS          string
	InstallDir  string // Program root (Windows custom dir; macOS /Applications/ScoreMakerHub.app; Linux /opt/score-maker-hub)
	ResourceDir string // Directory containing runtimes/ and bin/ helpers
	DataRoot    string // User-writable root (Windows == InstallDir; macOS Application Support; Linux XDG_DATA_HOME)
	DataDir     string
	UploadsDir  string
	OutputsDir  string
	ModelsDir   string
	SQLitePath  string
	RuntimeEnv  string
	PythonDir   string
	VenvsDir    string
	ToolsDir    string
	ConfigPath  string
	SetupExe    string
}

// ResolveDesktopPaths computes platform-appropriate paths.
// Windows keeps everything self-contained inside InstallDir (custom install directory supported).
// macOS and Linux install the app under system defaults and store writable venvs/data in user dirs.
func ResolveDesktopPaths(goos, exeDir, homeDir, xdgDataHome, envInstallDir, envDataRoot string) DesktopPaths {
	osName := strings.ToLower(strings.TrimSpace(goos))
	setupName := "smh-setup"
	if osName == "windows" {
		setupName = "smh-setup.exe"
	}

	var installDir, resourceDir, dataRoot string

	switch osName {
	case "windows":
		if strings.TrimSpace(envInstallDir) != "" {
			installDir = filepath.Clean(envInstallDir)
		} else {
			base := filepath.Clean(exeDir)
			if strings.EqualFold(filepath.Base(base), "bin") {
				installDir = filepath.Dir(base)
			} else {
				installDir = base
			}
		}
		resourceDir = installDir
		if strings.TrimSpace(envDataRoot) != "" {
			dataRoot = filepath.Clean(envDataRoot)
		} else {
			dataRoot = installDir
		}

	case "darwin":
		if strings.TrimSpace(envInstallDir) != "" {
			installDir = filepath.Clean(envInstallDir)
		} else {
			installDir = "/Applications/ScoreMakerHub.app"
		}
		resourceDir = filepath.Join(installDir, "Contents", "Resources")
		if strings.TrimSpace(envDataRoot) != "" {
			dataRoot = filepath.Clean(envDataRoot)
		} else {
			dataRoot = filepath.Join(homeDir, "Library", "Application Support", "ScoreMakerHub")
		}

	default: // linux and other unix
		if strings.TrimSpace(envInstallDir) != "" {
			installDir = filepath.Clean(envInstallDir)
		} else {
			installDir = "/opt/score-maker-hub"
		}
		resourceDir = installDir
		if strings.TrimSpace(envDataRoot) != "" {
			dataRoot = filepath.Clean(envDataRoot)
		} else if strings.TrimSpace(xdgDataHome) != "" {
			dataRoot = filepath.Join(xdgDataHome, "score-maker-hub")
		} else {
			dataRoot = filepath.Join(homeDir, ".local", "share", "score-maker-hub")
		}
	}

	dataDir := filepath.Join(dataRoot, "data")
	runtimeEnv := filepath.Join(dataRoot, "runtime-env")

	setupExe := filepath.Join(resourceDir, "bin", setupName)
	if osName == "darwin" {
		setupExe = filepath.Join(installDir, "Contents", "MacOS", setupName)
	}

	return DesktopPaths{
		OS:          osName,
		InstallDir:  installDir,
		ResourceDir: resourceDir,
		DataRoot:    dataRoot,
		DataDir:     dataDir,
		UploadsDir:  filepath.Join(dataDir, "uploads"),
		OutputsDir:  filepath.Join(dataDir, "outputs"),
		ModelsDir:   filepath.Join(dataDir, "models"),
		SQLitePath:  filepath.Join(dataDir, "score_maker_hub.db"),
		RuntimeEnv:  runtimeEnv,
		PythonDir:   filepath.Join(runtimeEnv, "python"),
		VenvsDir:    filepath.Join(runtimeEnv, "venvs"),
		ToolsDir:    filepath.Join(dataRoot, "tools"),
		ConfigPath:  filepath.Join(dataRoot, "config.yaml"),
		SetupExe:    setupExe,
	}
}
