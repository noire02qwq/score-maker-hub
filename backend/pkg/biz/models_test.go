package biz

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvaluateModelAvailability(t *testing.T) {
	// Neither CUDA nor HF token
	specs := EvaluateModelAvailability(false, false)
	byID := map[ModelID]ModelSpec{}
	for _, s := range specs {
		byID[s.ID] = s
	}
	if byID[ModelMuScriptor].Available {
		t.Fatalf("expected muscriptor disabled without HF token")
	}
	if byID[ModelMuScriptor].DisabledAction != "settings_hf" {
		t.Fatalf("unexpected action: %s", byID[ModelMuScriptor].DisabledAction)
	}
	if byID[ModelAriaAMT].Available {
		t.Fatalf("expected aria_amt disabled without CUDA")
	}
	if byID[ModelAriaAMT].DisabledAction != "settings_cuda" {
		t.Fatalf("unexpected action: %s", byID[ModelAriaAMT].DisabledAction)
	}
	if !byID[ModelDuET].Available || !byID[ModelTranskun].Available || !byID[ModelByteDance].Available {
		t.Fatalf("expected duet/transkun/bytedance available on CPU without HF token")
	}

	// Both CUDA and HF token
	specs = EvaluateModelAvailability(true, true)
	for _, s := range specs {
		if !s.Available {
			t.Fatalf("expected model %s available with CUDA + HF token, got reason=%s", s.ID, s.DisabledReason)
		}
	}
}

func TestInspectWeights(t *testing.T) {
	tmp := t.TempDir()
	duetDir := filepath.Join(tmp, "duet")
	if err := os.MkdirAll(duetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2048)
	if err := os.WriteFile(filepath.Join(duetDir, "config.json"), buf, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(duetDir, "model.safetensors"), buf, 0o644); err != nil {
		t.Fatal(err)
	}

	statuses := InspectWeights(tmp)
	byID := map[string]WeightStatus{}
	for _, ws := range statuses {
		byID[ws.ID] = ws
	}
	if byID["duet"].Status != "ready" {
		t.Fatalf("expected duet ready, got %s", byID["duet"].Status)
	}
	if byID["duet"].TotalBytes != 4096 {
		t.Fatalf("expected 4096 bytes, got %d", byID["duet"].TotalBytes)
	}
	if byID["transkun-v2"].Status != "builtin" {
		t.Fatalf("expected transkun-v2 builtin, got %s", byID["transkun-v2"].Status)
	}
	if byID["muscriptor-large"].Status != "missing" {
		t.Fatalf("expected muscriptor-large missing, got %s", byID["muscriptor-large"].Status)
	}
}
