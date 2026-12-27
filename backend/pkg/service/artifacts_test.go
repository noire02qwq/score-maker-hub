package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArtifactsTreeFileAndZipEndpoints(t *testing.T) {
	srv, cfg := newTestServer(t)

	// Create task
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"name":"PreviewSong","model_id":"duet"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task expected 201, got %d", rec.Code)
	}
	var task struct {
		ID        string `json:"id"`
		OutputDir string `json:"output_dir"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &task)
	_ = cfg

	// Populate sample artifacts
	if err := os.MkdirAll(task.OutputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	midiData := []byte("MThd\x00\x00\x00\x06\x00\x00\x00\x01\x01\xe0")
	_ = os.WriteFile(filepath.Join(task.OutputDir, "transcription.mid"), midiData, 0o644)
	_ = os.WriteFile(filepath.Join(task.OutputDir, "report.json"), []byte(`{"ok":true}`), 0o644)

	// 1. Tree
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+task.ID+"/artifacts/tree", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET tree expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var treeResp struct {
		FileCount int `json:"file_count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &treeResp)
	if treeResp.FileCount != 2 {
		t.Fatalf("expected file_count=2, got %d", treeResp.FileCount)
	}

	// 2. File (valid MIDI)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+task.ID+"/artifacts/file?path=transcription.mid", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET file expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("MThd")) {
		t.Fatalf("expected MThd MIDI header")
	}

	// 3. File (path traversal rejected)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+task.ID+"/artifacts/file?path=../evil", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for path traversal, got %d", rec.Code)
	}

	// 4. Streaming ZIP
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+task.ID+"/artifacts/zip", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET zip expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/zip") {
		t.Fatalf("expected application/zip content-type, got %q", rec.Header().Get("Content-Type"))
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatalf("invalid zip returned: %v", err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("expected 2 files in zip, got %d", len(zr.File))
	}
}
