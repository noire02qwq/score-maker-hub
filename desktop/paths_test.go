package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveDesktopPathsWindowsCustomDir(t *testing.T) {
	custom := filepath.Join("D:", "我的工具", "Score Maker Hub")
	exeDir := filepath.Join(custom, "bin")
	p := ResolveDesktopPaths("windows", exeDir, `C:\Users\demo`, "", "", "")

	if p.InstallDir != filepath.Clean(custom) {
		t.Fatalf("InstallDir = %q, want %q", p.InstallDir, filepath.Clean(custom))
	}
	if p.DataRoot != p.InstallDir {
		t.Fatalf("expected self-contained DataRoot == InstallDir on Windows, got %q", p.DataRoot)
	}
	if !strings.HasSuffix(p.SetupExe, "smh-setup.exe") {
		t.Fatalf("unexpected SetupExe: %q", p.SetupExe)
	}

	// Custom runtime_env_dir from config.yaml overrides PythonDir/PythonBinDir/VenvsDir
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.yaml")
	customRt := filepath.Join("E:", "PyDeps", "smh-env")
	content := "paths:\n  runtime_env_dir: \"" + filepath.ToSlash(customRt) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded := ReadRuntimeEnvDirFromConfig(cfgPath)
	p2 := ApplyRuntimeEnvDir(p, loaded)
	if p2.RuntimeEnv != filepath.Clean(customRt) {
		t.Fatalf("RuntimeEnv = %q, want %q", p2.RuntimeEnv, filepath.Clean(customRt))
	}
	if p2.PythonBinDir != filepath.Join(filepath.Clean(customRt), "bin") {
		t.Fatalf("PythonBinDir = %q", p2.PythonBinDir)
	}
	if p2.VenvsDir != filepath.Join(filepath.Clean(customRt), "venvs") {
		t.Fatalf("VenvsDir = %q", p2.VenvsDir)
	}
}

func TestResolveDesktopPathsMacOSDefault(t *testing.T) {
	p := ResolveDesktopPaths("darwin", "/Applications/ScoreMakerHub.app/Contents/MacOS", "/Users/alice", "", "", "")
	if p.InstallDir != "/Applications/ScoreMakerHub.app" {
		t.Fatalf("unexpected macOS InstallDir: %q", p.InstallDir)
	}
	if !strings.Contains(filepath.ToSlash(p.DataRoot), "/Users/alice/Library/Application Support/ScoreMakerHub") {
		t.Fatalf("unexpected macOS DataRoot: %q", p.DataRoot)
	}
}

func TestResolveDesktopPathsLinuxDefaultAndXDG(t *testing.T) {
	p1 := ResolveDesktopPaths("linux", "/opt/score-maker-hub", "/home/bob", "", "", "")
	if p1.InstallDir != "/opt/score-maker-hub" {
		t.Fatalf("unexpected linux InstallDir: %q", p1.InstallDir)
	}
	if !strings.Contains(filepath.ToSlash(p1.DataRoot), "/home/bob/.local/share/score-maker-hub") {
		t.Fatalf("unexpected linux default DataRoot: %q", p1.DataRoot)
	}

	p2 := ResolveDesktopPaths("linux", "/opt/score-maker-hub", "/home/bob", "/mnt/xdg", "", "")
	if !strings.Contains(filepath.ToSlash(p2.DataRoot), "/mnt/xdg/score-maker-hub") {
		t.Fatalf("unexpected linux XDG DataRoot: %q", p2.DataRoot)
	}
}
