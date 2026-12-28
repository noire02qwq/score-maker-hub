package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const SetupVersion = "0.2.0"

func userPathDirsForLayout(layout Layout) []string {
	dirs := []string{
		layout.PythonBinDir,
		filepath.Join(layout.ResourceDir, "tools", "uv"),
		filepath.Join(layout.ResourceDir, "tools", "ffmpeg"),
	}
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		if strings.TrimSpace(d) != "" {
			out = append(out, filepath.Clean(d))
		}
	}
	return out
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: smh-setup <check|install|repair|clean-path|version> [flags]")
		os.Exit(2)
	}
	sub := os.Args[1]
	fs := flag.NewFlagSet(sub, flag.ExitOnError)
	installDir := fs.String("install-dir", "", "installation directory (Windows custom dir)")
	dataRoot := fs.String("data-root", "", "user-writable data/runtime root")
	runtimeEnvDir := fs.String("runtime-env-dir", "", "custom directory for Python 3.11/3.12, venvs, and caches")
	torchBackend := fs.String("torch-backend", "auto", "PyTorch backend: auto|cpu|cu126|mps")
	mirror := fs.String("mirror", "cn", "download mirror: cn|global")
	jsonOut := fs.Bool("json", false, "output structured JSON")
	skipVenvs := fs.Bool("skip-venvs", false, "skip Python venv creation")
	addToPath := fs.Bool("add-to-path", runtime.GOOS == "windows", "add Python bin, uv, and ffmpeg to user PATH (Windows)")
	dryRun := fs.Bool("dry-run", false, "print plan without executing")
	_ = fs.Parse(os.Args[2:])

	if sub == "version" {
		fmt.Printf("smh-setup %s (%s/%s)\n", SetupVersion, runtime.GOOS, runtime.GOARCH)
		return
	}

	homeDir, _ := os.UserHomeDir()
	host := DetectHost()
	baseLayout := ResolveLayout(host.OS, *installDir, *dataRoot, homeDir, os.Getenv("XDG_DATA_HOME"))
	effectiveRtEnv := strings.TrimSpace(*runtimeEnvDir)
	if effectiveRtEnv == "" {
		effectiveRtEnv = ReadRuntimeEnvDirFromConfig(baseLayout.ConfigPath)
	}
	layout := ResolveLayoutWithRuntimeEnv(host.OS, *installDir, *dataRoot, effectiveRtEnv, homeDir, os.Getenv("XDG_DATA_HOME"))

	switch sub {
	case "check":
		report := CheckDependencies(host, layout)
		if *jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(report)
			return
		}
		fmt.Printf("OS: %s/%s (distro=%s) | NVIDIA: %v | Torch: %s\n",
			report.OS, report.Arch, report.Distro.Family, report.NvidiaPresent, report.TorchBackend)
		fmt.Printf("InstallDir: %s\nDataRoot:   %s\nRuntimeEnv: %s\n", report.InstallDir, report.DataRoot, layout.RuntimeEnv)
		for _, it := range report.Items {
			fmt.Printf("  [%-8s] %-28s %s\n", it.Status, it.Label, it.Detail)
		}
	case "clean-path":
		if err := RemoveDirsFromUserPath(userPathDirsForLayout(layout)); err != nil {
			fmt.Fprintf(os.Stderr, "clean-path failed: %v\n", err)
			os.Exit(1)
		}
		emitProgress(os.Stdout, *jsonOut, "user-path", "done", "removed Score Maker Hub entries from user PATH")
	case "install", "repair":
		if err := WriteDesktopConfig(layout, *mirror); err != nil {
			fmt.Fprintf(os.Stderr, "write config failed: %v\n", err)
			os.Exit(1)
		}
		opts := InstallOptions{
			TorchBackend: *torchBackend,
			Mirror:       *mirror,
			SkipVenvs:    *skipVenvs,
			JSONOutput:   *jsonOut,
			DryRun:       *dryRun,
		}
		steps := BuildInstallPlan(host, layout, opts)
		if err := ExecutePlan(os.Stdout, steps, opts); err != nil {
			fmt.Fprintf(os.Stderr, "%s failed: %v\n", sub, err)
			os.Exit(1)
		}
		if *addToPath && !*dryRun {
			dirs := userPathDirsForLayout(layout)
			if err := AddDirsToUserPath(dirs); err != nil {
				emitProgress(os.Stdout, *jsonOut, "user-path", "warn", err.Error())
			} else {
				emitProgress(os.Stdout, *jsonOut, "user-path", "done", "added to user PATH: "+strings.Join(dirs, ";"))
			}
		}
		emitProgress(os.Stdout, *jsonOut, "complete", "ok", "smh-setup "+sub+" completed")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s (expected check|install|repair|clean-path|version)\n", sub)
		os.Exit(2)
	}
}
