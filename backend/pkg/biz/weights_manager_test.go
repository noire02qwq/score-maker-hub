package biz

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
