package main

import (
	"bytes"
	"os"
	"path/filepath"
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
	foundDuetZip := false
	foundAriaZip := false
	for _, st := range plan {
		joined := strings.ToLower(st.ID + " " + st.Description + " " + st.Command + " " + strings.Join(st.Args, " "))
		if strings.Contains(joined, "cuda-toolkit") || strings.Contains(joined, "nvidia-driver") || strings.Contains(joined, "cudnn") {
			t.Fatalf("plan MUST NEVER install CUDA/drivers: %+v", st)
		}
		if st.ID == "venv-torch-bytedance" && strings.Contains(strings.Join(st.Args, " "), "numpy<2.0") {
			foundByteDanceNumpy = true
		}
		if st.ID == "venv-pkgs-duet-transkun" && strings.Contains(strings.Join(st.Args, " "), "wei-zeng98/DuET/archive/refs/heads/main.zip") {
			foundDuetZip = true
		}
		if st.ID == "venv-pkgs-aria" && strings.Contains(strings.Join(st.Args, " "), "EleutherAI/aria-amt/archive/refs/heads/main.zip") {
			foundAriaZip = true
		}
	}
	if !foundByteDanceNumpy {
		t.Fatal("expected bytedance torch step to pin numpy<2.0")
	}
	if !foundDuetZip {
		t.Fatal("expected duet-transkun step to install DuET zipball without git")
	}
	if !foundAriaZip {
		t.Fatal("expected aria step to install aria-amt zipball without git")
	}

	// Verify custom runtime-env directory isolates ALL uv/pip/tmp caches away from C:\
	customRt := filepath.Join("D:", "CustomPy")
	winLayout := ResolveLayoutWithRuntimeEnv("windows", filepath.Join("E:", "SMH"), "", customRt, `C:\Users\demo`, "")
	winPlan := BuildInstallPlan(HostInfo{OS: "windows", Arch: "amd64"}, winLayout, InstallOptions{TorchBackend: "cpu", Mirror: "cn"})
	found312Default := false
	found311 := false
	for _, st := range winPlan {
		joinedArgs := strings.Join(st.Args, " ")
		joinedEnv := strings.Join(st.Env, "\n")
		if st.ID == "uv-python-install-312" {
			found312Default = strings.Contains(joinedArgs, "--default") && strings.Contains(joinedArgs, "--cache-dir")
		}
		if st.ID == "uv-python-install-311" {
			found311 = strings.Contains(joinedArgs, "--cache-dir")
		}
		for _, wantKey := range []string{
			"UV_PYTHON_INSTALL_DIR=" + filepath.Join(customRt, "python"),
			"UV_PYTHON_BIN_DIR=" + filepath.Join(customRt, "bin"),
			"UV_CACHE_DIR=" + filepath.Join(customRt, "cache", "uv"),
			"TMP=" + filepath.Join(customRt, "tmp"),
			"TEMP=" + filepath.Join(customRt, "tmp"),
		} {
			if !strings.Contains(joinedEnv, wantKey) {
				t.Fatalf("step %s missing %q in env:\n%s", st.ID, wantKey, joinedEnv)
			}
		}
	}
	if !found312Default || !found311 {
		t.Fatalf("expected uv-python-install-312 (--default) and uv-python-install-311 with --cache-dir")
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

func TestCheckDependenciesStructureAndBundledTools(t *testing.T) {
	tmp := t.TempDir()
	host := HostInfo{OS: "windows", Arch: "amd64", NvidiaPresent: false}
	layout := ResolveLayout("windows", tmp, "", tmp, "")

	// Place fake bundled uv.exe and ffmpeg.exe in ResourceDir/tools
	uvBundled := filepath.Join(layout.ResourceDir, "tools", "uv", "uv.exe")
	ffBundled := filepath.Join(layout.ResourceDir, "tools", "ffmpeg", "ffmpeg.exe")
	for _, p := range []string{uvBundled, ffBundled} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("stub"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	report := CheckDependencies(host, layout)
	if report.TorchBackend != "cpu" {
		t.Fatalf("expected cpu torch backend without nvidia, got %q", report.TorchBackend)
	}
	if len(report.Items) < 8 {
		t.Fatalf("expected at least 8 diagnostic items, got %d", len(report.Items))
	}

	foundUV := false
	foundFF := false
	for _, it := range report.Items {
		if it.ID == "git" && it.Required {
			t.Fatalf("expected git to be optional, got required: %+v", it)
		}
		if it.ID == "uv" && it.Status == "ok" && it.Path == uvBundled {
			foundUV = true
		}
		if it.ID == "ffmpeg" && it.Status == "ok" && it.Path == ffBundled {
			foundFF = true
		}
	}
	if !foundUV {
		t.Fatalf("expected bundled uv to be preferred: %+v", report.Items)
	}
	if !foundFF {
		t.Fatalf("expected bundled ffmpeg to be preferred: %+v", report.Items)
	}
}
