package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuildInstallPlanNeverInstallsCUDAAndPinsByteDanceNumpy(t *testing.T) {
	host := HostInfo{OS: "linux", Arch: "amd64", Distro: DistroInfo{Family: "debian", ID: "debian"}, NvidiaPresent: true}
	layout := ResolveLayout("linux", "", "", "/home/bob", "")
	plan := BuildInstallPlan(host, layout, InstallOptions{TorchBackend: "auto", Mirror: "cn"})

	if len(plan) < 10 {
		t.Fatalf("expected rich install plan, got %d steps", len(plan))
	}

	foundByteDanceNumpy := false
	for _, st := range plan {
		joined := strings.ToLower(st.ID + " " + st.Description + " " + st.Command + " " + strings.Join(st.Args, " "))
		if strings.Contains(joined, "cuda-toolkit") || strings.Contains(joined, "nvidia-driver") || strings.Contains(joined, "cudnn") {
			t.Fatalf("plan MUST NEVER install CUDA/drivers: %+v", st)
		}
		if st.ID == "venv-torch-bytedance" && strings.Contains(strings.Join(st.Args, " "), "numpy<2.0") {
			foundByteDanceNumpy = true
		}
	}
	if !foundByteDanceNumpy {
		t.Fatal("expected bytedance torch step to pin numpy<2.0")
	}

	// Dry-run emits JSON progress cleanly
	var buf bytes.Buffer
	if err := ExecutePlan(&buf, plan[:2], InstallOptions{DryRun: true, JSONOutput: true}); err != nil {
		t.Fatalf("dry-run ExecutePlan: %v", err)
	}
	if !strings.Contains(buf.String(), `"status":"dry-run"`) {
		t.Fatalf("expected dry-run JSON line, got: %s", buf.String())
	}
}

func TestCheckDependenciesStructure(t *testing.T) {
	host := HostInfo{OS: "windows", Arch: "amd64", NvidiaPresent: false}
	layout := ResolveLayout("windows", t.TempDir(), "", t.TempDir(), "")
	report := CheckDependencies(host, layout)
	if report.TorchBackend != "cpu" {
		t.Fatalf("expected cpu torch backend without nvidia, got %q", report.TorchBackend)
	}
	if len(report.Items) < 8 {
		t.Fatalf("expected at least 8 diagnostic items, got %d", len(report.Items))
	}
}
