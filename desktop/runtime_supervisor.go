package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

type RuntimeSupervisor struct {
	mu       sync.Mutex
	paths    DesktopPaths
	bandURL  string
	pianoURL string
	bandCmd  *exec.Cmd
	pianoCmd *exec.Cmd
}

func NewRuntimeSupervisor(paths DesktopPaths, bandURL, pianoURL string) *RuntimeSupervisor {
	return &RuntimeSupervisor{
		paths:    paths,
		bandURL:  bandURL,
		pianoURL: pianoURL,
	}
}

func (s *RuntimeSupervisor) findHostPython(venvName string) string {
	candidates := []string{
		filepath.Join(s.paths.VenvsDir, venvName, "Scripts", "python.exe"),
		filepath.Join(s.paths.VenvsDir, venvName, "bin", "python"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

func (s *RuntimeSupervisor) buildEnv(role, port string) []string {
	env := os.Environ()
	pathKey := "PATH"
	extraPath := []string{
		s.paths.PythonBinDir,
		filepath.Join(s.paths.ResourceDir, "tools", "ffmpeg"),
		filepath.Join(s.paths.ResourceDir, "tools", "ffmpeg", "bin"),
		filepath.Join(s.paths.ResourceDir, "tools", "uv"),
		filepath.Join(s.paths.ToolsDir, "ffmpeg"),
		filepath.Join(s.paths.ToolsDir, "ffmpeg", "bin"),
		filepath.Join(s.paths.ToolsDir, "uv"),
		filepath.Join(s.paths.ToolsDir, "git", "cmd"),
		filepath.Join(s.paths.ToolsDir, "git", "bin"),
	}
	sep := string(os.PathListSeparator)
	joined := ""
	for _, p := range extraPath {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			joined += p + sep
		}
	}
	env = append(env,
		pathKey+"="+joined+os.Getenv("PATH"),
		"RUNTIME_ROLE="+role,
		"RUNTIME_PORT="+port,
		"DATA_DIR="+s.paths.DataDir,
		"MODELS_DIR="+s.paths.ModelsDir,
		"SMH_VENVS_DIR="+s.paths.VenvsDir,
		"PYTHONPATH="+filepath.Join(s.paths.ResourceDir, "runtimes", "common"),
		"PYTHONUNBUFFERED=1",
		"PYTORCH_CUDA_ALLOC_CONF=expandable_segments:True",
	)
	return env
}

// Start attempts to start local runtime-band and runtime-piano processes if their venvs exist.
// Missing venvs are non-fatal so the desktop UI still opens and guides the user via Diagnostics/Repair.
func (s *RuntimeSupervisor) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.bandCmd == nil {
		if py := s.findHostPython("band"); py != "" {
			runner := filepath.Join(s.paths.ResourceDir, "runtimes", "band", "runner.py")
			if _, err := os.Stat(runner); err == nil {
				cmd := exec.Command(py, runner)
				cmd.Dir = filepath.Dir(runner)
				cmd.Env = s.buildEnv("band", "24201")
				configureProcessGroup(cmd)
				if err := cmd.Start(); err == nil {
					s.bandCmd = cmd
				}
			}
		}
	}
	if s.pianoCmd == nil {
		if py := s.findHostPython("piano-host"); py != "" {
			runner := filepath.Join(s.paths.ResourceDir, "runtimes", "piano", "runner.py")
			if _, err := os.Stat(runner); err == nil {
				cmd := exec.Command(py, runner)
				cmd.Dir = filepath.Dir(runner)
				cmd.Env = s.buildEnv("piano", "24202")
				configureProcessGroup(cmd)
				if err := cmd.Start(); err == nil {
					s.pianoCmd = cmd
				}
			}
		}
	}
}

func (s *RuntimeSupervisor) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bandCmd != nil {
		terminateProcessGroup(s.bandCmd)
		s.bandCmd = nil
	}
	if s.pianoCmd != nil {
		terminateProcessGroup(s.pianoCmd)
		s.pianoCmd = nil
	}
}

func (s *RuntimeSupervisor) HealthCheck(targetURL string) bool {
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(targetURL + "/internal/health")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func openPathInOS(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer.exe", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	case "linux":
		return exec.Command("xdg-open", path).Start()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}
