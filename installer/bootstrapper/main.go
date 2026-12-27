package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
)

const SetupVersion = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: smh-setup <check|install|repair|version> [flags]")
		os.Exit(2)
	}
	sub := os.Args[1]
	fs := flag.NewFlagSet(sub, flag.ExitOnError)
	installDir := fs.String("install-dir", "", "installation directory (Windows custom dir)")
	dataRoot := fs.String("data-root", "", "user-writable data/runtime root")
	torchBackend := fs.String("torch-backend", "auto", "PyTorch backend: auto|cpu|cu126|mps")
	mirror := fs.String("mirror", "cn", "download mirror: cn|global")
	jsonOut := fs.Bool("json", false, "output structured JSON")
	skipVenvs := fs.Bool("skip-venvs", false, "skip Python venv creation")
	dryRun := fs.Bool("dry-run", false, "print plan without executing")
	_ = fs.Parse(os.Args[2:])

	if sub == "version" {
		fmt.Printf("smh-setup %s (%s/%s)\n", SetupVersion, runtime.GOOS, runtime.GOARCH)
		return
	}

	homeDir, _ := os.UserHomeDir()
	host := DetectHost()
	layout := ResolveLayout(host.OS, *installDir, *dataRoot, homeDir, os.Getenv("XDG_DATA_HOME"))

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
		fmt.Printf("InstallDir: %s\nDataRoot:   %s\n", report.InstallDir, report.DataRoot)
		for _, it := range report.Items {
			fmt.Printf("  [%-8s] %-28s %s\n", it.Status, it.Label, it.Detail)
		}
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
		emitProgress(os.Stdout, *jsonOut, "complete", "ok", "smh-setup "+sub+" completed")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s (expected check|install|repair|version)\n", sub)
		os.Exit(2)
	}
}
