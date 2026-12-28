package biz

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWeightsManagerDownloadAtomicAndReady(t *testing.T) {
	payload := bytes.Repeat([]byte("A"), 4096)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4096")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	modelsDir := t.TempDir()
	catalog := []WeightSpec{
		{
			ID:          "test-duet",
			ModelID:     ModelDuET,
			DisplayName: "Test DuET",
			SubDir:      "duet",
			MarkerFiles: []string{"config.json", "model.safetensors"},
			Files: []WeightFile{
				{Name: "config.json", OfficialURL: srv.URL + "/config.json", MirrorURL: srv.URL + "/config.json"},
				{Name: "model.safetensors", OfficialURL: srv.URL + "/model.safetensors", MirrorURL: srv.URL + "/model.safetensors"},
			},
			RequiresHFToken: false,
		},
	}

	wm := NewWeightsManager(modelsDir, catalog, srv.Client())
	if err := wm.StartDownload("test-duet", "hf-mirror", ""); err != nil {
		t.Fatalf("StartDownload failed: %v", err)
	}

	// Wait for completion
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		list := wm.List()
		if len(list) == 1 && list[0].Status == "ready" {
			if list[0].TotalBytes != 8192 {
				t.Fatalf("expected total_bytes=8192, got %d", list[0].TotalBytes)
			}
			if list[0].Percent != 100 {
				t.Fatalf("expected percent=100, got %d", list[0].Percent)
			}
			// Verify no leftover .part files
			if _, err := os.Stat(filepath.Join(modelsDir, "duet", "model.safetensors.part")); !os.IsNotExist(err) {
				t.Fatalf("expected no .part file left behind")
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for download ready, last status=%+v", wm.List())
}

func TestWeightsManagerGatingAndDuplicate(t *testing.T) {
	blockCh := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4096")
		_, _ = w.Write(bytes.Repeat([]byte("B"), 512))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-blockCh
	}))
	defer func() {
		close(blockCh)
		srv.Close()
	}()

	modelsDir := t.TempDir()
	catalog := []WeightSpec{
		{
			ID:              "gated-model",
			ModelID:         ModelMuScriptor,
			SubDir:          "muscriptor/small",
			MarkerFiles:     []string{"model.safetensors"},
			Files:           []WeightFile{{Name: "model.safetensors", OfficialURL: srv.URL, MirrorURL: srv.URL}},
			RequiresHFToken: true,
		},
		{
			ID:              "open-model",
			ModelID:         ModelByteDance,
			SubDir:          "bytedance-piano",
			MarkerFiles:     []string{"m.pth"},
			Files:           []WeightFile{{Name: "m.pth", OfficialURL: srv.URL, MirrorURL: srv.URL}},
			RequiresHFToken: false,
		},
	}

	wm := NewWeightsManager(modelsDir, catalog, srv.Client())

	// Gated requires HF token
	if err := wm.StartDownload("gated-model", "hf", ""); !errors.Is(err, ErrHFTokenRequired) {
		t.Fatalf("expected ErrHFTokenRequired, got %v", err)
	}

	// DownloadAll skips gated model without token
	started, skipped := wm.StartDownloadAll("hf-mirror", "")
	if len(started) != 1 || started[0] != "open-model" {
		t.Fatalf("expected started=[open-model], got %v", started)
	}
	if len(skipped) != 1 || skipped[0].ID != "gated-model" {
		t.Fatalf("expected skipped=[gated-model], got %+v", skipped)
	}

	// Duplicate start while downloading returns ErrAlreadyDownloading
	if err := wm.StartDownload("open-model", "hf-mirror", ""); !errors.Is(err, ErrAlreadyDownloading) {
		t.Fatalf("expected ErrAlreadyDownloading, got %v", err)
	}

	// Cancel cleans up and reverts to missing
	if ok := wm.Cancel("open-model"); !ok {
		t.Fatalf("expected Cancel to return true")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		list := wm.List()
		for _, ws := range list {
			if ws.ID == "open-model" && ws.Status == "missing" {
				if _, err := os.Stat(filepath.Join(modelsDir, "bytedance-piano", "m.pth.part")); !os.IsNotExist(err) {
					t.Fatalf("expected .part file cleaned after cancel")
				}
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for cancelled download to return to missing: %+v", wm.List())
}

func TestWeightsManagerPreservesAuthAcrossHFHostsAndStripsCDN(t *testing.T) {
	for _, host := range []string{"huggingface.co", "cdn.huggingface.co", "hf-mirror.com", "sub.hf-mirror.com", "127.0.0.1", "localhost"} {
		if !isHFAuthHost(host) {
			t.Errorf("expected isHFAuthHost(%q) = true", host)
		}
	}
	for _, host := range []string{"modelscope.cn", "cas-bridge.xethub.hf.co", "zenodo.org", "example.com"} {
		if isHFAuthHost(host) {
			t.Errorf("expected isHFAuthHost(%q) = false", host)
		}
	}

	wm := NewWeightsManager(t.TempDir(), nil, nil)
	if wm.client.CheckRedirect == nil {
		t.Fatalf("expected default client CheckRedirect to be configured")
	}

	viaReq, _ := http.NewRequest(http.MethodGet, "https://hf-mirror.com/MuScriptor/muscriptor-medium/resolve/main/model.safetensors", nil)
	viaReq.Header.Set("Authorization", "Bearer hf_test_token")

	hfReq, _ := http.NewRequest(http.MethodGet, "https://huggingface.co/MuScriptor/muscriptor-medium/resolve/main/model.safetensors", nil)
	if err := wm.client.CheckRedirect(hfReq, []*http.Request{viaReq}); err != nil {
		t.Fatalf("unexpected CheckRedirect error for HF host: %v", err)
	}
	if got := hfReq.Header.Get("Authorization"); got != "Bearer hf_test_token" {
		t.Fatalf("expected Authorization preserved on HF redirect, got %q", got)
	}

	cdnReq, _ := http.NewRequest(http.MethodGet, "https://modelscope.cn/models/MuScriptor/muscriptor-medium/resolve/master/model.safetensors", nil)
	if err := wm.client.CheckRedirect(cdnReq, []*http.Request{viaReq}); err != nil {
		t.Fatalf("unexpected CheckRedirect error for non-HF host: %v", err)
	}
	if got := cdnReq.Header.Get("Authorization"); got != "" {
		t.Fatalf("expected Authorization stripped on non-HF host, got %q", got)
	}
}

func TestWeightsManagerFallsBackToMirrorWhenOfficialUnreachable(t *testing.T) {
	payload := bytes.Repeat([]byte("C"), 4096)
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4096")
		_, _ = w.Write(payload)
	}))
	defer mirror.Close()
	// Official host is a closed listener -> connection error (simulates TLS handshake timeout / GFW).
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()

	catalog := []WeightSpec{
		{
			ID:              "open-model",
			ModelID:         ModelDuET,
			SubDir:          "duet",
			MarkerFiles:     []string{"model.safetensors"},
			Files:           []WeightFile{{Name: "model.safetensors", OfficialURL: deadURL + "/m", MirrorURL: mirror.URL + "/m"}},
			RequiresHFToken: false,
			GatePageURL:     "https://huggingface.co/Wayne42/DuET",
		},
	}
	modelsDir := t.TempDir()
	wm := NewWeightsManager(modelsDir, catalog, mirror.Client())
	// User picked official source, but it is unreachable: must auto-fallback to mirror, no token needed.
	if err := wm.StartDownload("open-model", "hf", ""); err != nil {
		t.Fatalf("StartDownload failed: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		list := wm.List()
		if len(list) == 1 && list[0].Status == "ready" {
			return
		}
		if len(list) == 1 && list[0].Status == "error" {
			t.Fatalf("expected automatic fallback to mirror, got error: %s", list[0].DownloadError)
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for fallback download, last=%+v", wm.List())
}

func TestWeightsManagerFriendly403Message(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	gateURL := "https://huggingface.co/MuScriptor/muscriptor-medium"
	catalog := []WeightSpec{
		{
			ID:              "muscriptor-medium",
			ModelID:         ModelMuScriptor,
			SubDir:          "muscriptor/medium",
			MarkerFiles:     []string{"model.safetensors"},
			Files:           []WeightFile{{Name: "model.safetensors", OfficialURL: srv.URL, MirrorURL: srv.URL}},
			RequiresHFToken: true,
			GatePageURL:     gateURL,
		},
	}

	wm := NewWeightsManager(t.TempDir(), catalog, srv.Client())
	if err := wm.StartDownload("muscriptor-medium", "hf", "hf_dummy"); err != nil {
		t.Fatalf("StartDownload failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		list := wm.List()
		if len(list) == 1 && list[0].Status == "error" {
			msg := list[0].DownloadError
			if !strings.Contains(msg, "403") || !strings.Contains(msg, gateURL) || !strings.Contains(msg, "许可") {
				t.Fatalf("expected friendly 403 error mentioning gate URL and license, got %q", msg)
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for error state: %+v", wm.List())
}

func TestInspectWeightsAcceptsSmallJSONConfigAndRejectsTinyBinary(t *testing.T) {
	modelsDir := t.TempDir()
	duetDir := filepath.Join(modelsDir, "duet")
	if err := os.MkdirAll(duetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(duetDir, "config.json"), bytes.Repeat([]byte("{"), 865), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(duetDir, "model.safetensors"), bytes.Repeat([]byte("W"), 2048), 0o644); err != nil {
		t.Fatal(err)
	}

	statuses := InspectWeights(modelsDir)
	var duetStatus *WeightStatus
	for i := range statuses {
		if statuses[i].ID == "duet" {
			duetStatus = &statuses[i]
			break
		}
	}
	if duetStatus == nil || duetStatus.Status != "ready" {
		t.Fatalf("expected duet to be ready with 865B config.json, got %+v", duetStatus)
	}

	// Tiny binary weight should still be rejected as invalid/missing
	if IsValidWeightFile("model.safetensors", 512) {
		t.Fatalf("expected 512B model.safetensors to be invalid")
	}
	if !IsValidWeightFile("config.json", 865) {
		t.Fatalf("expected 865B config.json to be valid")
	}
	if IsValidWeightFile("config.json", 0) {
		t.Fatalf("expected 0B config.json to be invalid")
	}
}

func TestWeightsManagerChunkedTransferUsesEstimatedMB(t *testing.T) {
	blockCh := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Deliberately do not set Content-Length (chunked response, ContentLength == -1)
		fl, _ := w.(http.Flusher)
		_, _ = w.Write(bytes.Repeat([]byte("Z"), 512*1024))
		if fl != nil {
			fl.Flush()
		}
		<-blockCh
	}))
	defer func() {
		close(blockCh)
		srv.Close()
	}()

	catalog := []WeightSpec{
		{
			ID:          "chunked-model",
			ModelID:     ModelByteDance,
			SubDir:      "bytedance-piano",
			MarkerFiles: []string{"weights.pth"},
			Files:       []WeightFile{{Name: "weights.pth", OfficialURL: srv.URL, MirrorURL: srv.URL}},
			EstimatedMB: 2,
		},
	}

	wm := NewWeightsManager(t.TempDir(), catalog, srv.Client())
	if err := wm.StartDownload("chunked-model", "hf", ""); err != nil {
		t.Fatalf("StartDownload failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		list := wm.List()
		if len(list) == 1 && list[0].Status == "downloading" && list[0].DownloadedBytes >= 512*1024 {
			if list[0].ExpectedBytes != 2*1024*1024 {
				t.Fatalf("expected fallback expected_bytes=%d, got %d", 2*1024*1024, list[0].ExpectedBytes)
			}
			if list[0].Percent <= 0 {
				t.Fatalf("expected percent > 0 on chunked transfer, got %d", list[0].Percent)
			}
			wm.Cancel("chunked-model")
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	wm.Cancel("chunked-model")
	t.Fatalf("timed out waiting for chunked progress: %+v", wm.List())
}
