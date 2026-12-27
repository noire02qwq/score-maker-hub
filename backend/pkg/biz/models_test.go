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
	if byID[ModelMuScriptor].DisabledAction != "settings_hf" || byID[ModelMuScriptor].DisabledReasonKey != "models.disabled.hfToken" {
		t.Fatalf("unexpected action/key: %s / %s", byID[ModelMuScriptor].DisabledAction, byID[ModelMuScriptor].DisabledReasonKey)
	}
	if byID[ModelAriaAMT].Available {
		t.Fatalf("expected aria_amt disabled without CUDA")
	}
	if byID[ModelAriaAMT].DisabledAction != "settings_cuda" || byID[ModelAriaAMT].DisabledReasonKey != "models.disabled.cuda" {
		t.Fatalf("unexpected action/key: %s / %s", byID[ModelAriaAMT].DisabledAction, byID[ModelAriaAMT].DisabledReasonKey)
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

func TestModelRegistryOrderingAndMusicXMLMetadata(t *testing.T) {
	specs := ModelRegistry()
	if len(specs) != 5 {
		t.Fatalf("expected 5 models, got %d", len(specs))
	}
	if specs[0].ID != ModelDuET || specs[1].ID != ModelMuScriptor {
		t.Fatalf("expected duet and muscriptor first, got %s and %s", specs[0].ID, specs[1].ID)
	}
	for i, s := range specs {
		hasXML := false
		for _, out := range s.Outputs {
			if out == "score.musicxml" {
				hasXML = true
				break
			}
		}
		if !hasXML {
			t.Fatalf("model %s missing score.musicxml in outputs: %v", s.ID, s.Outputs)
		}
		if s.DescriptionKey == "" {
			t.Fatalf("model %s missing description_key", s.ID)
		}
		if i < 2 {
			if s.MusicXMLMode != "native" || s.MusicXMLLabel != "自带xml" || s.MusicXMLLabelKey != "models.xmlBadge.native" {
				t.Fatalf("model %s expected native/自带xml, got %s/%s/%s", s.ID, s.MusicXMLMode, s.MusicXMLLabel, s.MusicXMLLabelKey)
			}
		} else {
			if s.MusicXMLMode != "adapted" || s.MusicXMLLabel != "适配转xml" || s.MusicXMLLabelKey != "models.xmlBadge.adapted" {
				t.Fatalf("model %s expected adapted/适配转xml, got %s/%s/%s", s.ID, s.MusicXMLMode, s.MusicXMLLabel, s.MusicXMLLabelKey)
			}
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
