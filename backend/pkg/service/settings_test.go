package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/runner"
)

func newTestServer(t *testing.T) (*khttp.Server, *conf.Config) {
	t.Helper()
	tmp := t.TempDir()
	cfg := conf.Default()
	cfg.Paths.ModelsDir = tmp
	cfg.Paths.UploadsDir = tmp
	cfg.Paths.OutputsDir = tmp
	cfg.Paths.DefaultOutputDir = tmp
	cfg.Paths.HostOutputRoot = tmp
	cfg.Runtimes.BandURL = "http://127.0.0.1:29991"
	cfg.Runtimes.PianoURL = "http://127.0.0.1:29992"

	mem := data.NewMemoryStore(tmp, "https://hf-mirror.com", "")
	runners := runner.NewClient(cfg.Runtimes.BandURL, cfg.Runtimes.PianoURL)
	api := NewAPI(cfg, mem, mem, runners)
	srv := khttp.NewServer(khttp.Address(":0"))
	api.Register(srv)
	return srv, cfg
}

func TestSettingsGetPutAndCapabilitiesGate(t *testing.T) {
	srv, _ := newTestServer(t)

	// 1. GET initial settings
	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /settings expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var initial map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &initial); err != nil {
		t.Fatal(err)
	}
	if initial["theme"] != "nord-stage" {
		t.Fatalf("expected default theme nord-stage, got %v", initial["theme"])
	}
	if initial["locale"] != "zh-CN" {
		t.Fatalf("expected default locale zh-CN, got %v", initial["locale"])
	}
	if initial["hf_token_configured"] != false {
		t.Fatalf("expected hf_token_configured=false, got %v", initial["hf_token_configured"])
	}

	// 2. PUT update theme (legacy 'dark' -> 'yamaha-montage'), locale, and hf_token
	body := `{"theme":"dark","locale":"en-US","hf_token":"hf_1234567890abcd","hf_endpoint":"https://huggingface.co"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/settings", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /settings expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	rawResp := rec.Body.String()
	if strings.Contains(rawResp, "hf_1234567890abcd") {
		t.Fatalf("raw HF token MUST NOT be returned: %s", rawResp)
	}
	var updated map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated["theme"] != "yamaha-montage" {
		t.Fatalf("expected normalized theme yamaha-montage, got %v", updated["theme"])
	}
	if updated["locale"] != "en-US" {
		t.Fatalf("expected locale en-US, got %v", updated["locale"])
	}
	if updated["hf_token_configured"] != true {
		t.Fatalf("expected hf_token_configured=true")
	}
	if updated["hf_token_masked"] != "hf_1...abcd" {
		t.Fatalf("expected masked token hf_1...abcd, got %v", updated["hf_token_masked"])
	}

	// 3. Capabilities should now unlock muscriptor
	req = httptest.NewRequest(http.MethodGet, "/api/v1/system/capabilities", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /capabilities expected 200, got %d", rec.Code)
	}
	var caps struct {
		HFTokenConfigured bool `json:"hf_token_configured"`
		Models            []struct {
			ID        string `json:"id"`
			Available bool   `json:"available"`
		} `json:"models"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &caps)
	if !caps.HFTokenConfigured {
		t.Fatalf("expected capabilities.hf_token_configured=true")
	}
	for _, m := range caps.Models {
		if m.ID == "muscriptor" && !m.Available {
			t.Fatalf("expected muscriptor unlocked after saving HF token")
		}
	}

	// 4. Clear HF token
	req = httptest.NewRequest(http.MethodPut, "/api/v1/settings", bytes.NewBufferString(`{"clear_hf_token":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT clear_hf_token expected 200, got %d", rec.Code)
	}
	var cleared map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &cleared)
	if cleared["hf_token_configured"] != false {
		t.Fatalf("expected hf_token_configured=false after clear")
	}
}

func TestCudaProbeEndpoint(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/cuda/probe", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /system/cuda/probe expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["available"]; !ok {
		t.Fatalf("expected available field in cuda probe response")
	}
	if _, ok := payload["download_links"]; !ok {
		t.Fatalf("expected download_links field in cuda probe response")
	}
}

func TestWeightsDownloadEndpoints(t *testing.T) {
	srv, _ := newTestServer(t)

	// Gated weight without HF token should return 400
	req := httptest.NewRequest(http.MethodPost, "/api/v1/models/weights/muscriptor-small/download", bytes.NewBufferString(`{"source":"hf-mirror"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for muscriptor-small download without HF token, got %d: %s", rec.Code, rec.Body.String())
	}

	// Unknown weight returns 404
	req = httptest.NewRequest(http.MethodPost, "/api/v1/models/weights/nonexistent/download", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown weight, got %d: %s", rec.Code, rec.Body.String())
	}

	// Cancel non-running weight returns 200 with cancelled: false
	req = httptest.NewRequest(http.MethodPost, "/api/v1/models/weights/duet/cancel", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for cancel, got %d: %s", rec.Code, rec.Body.String())
	}
}
