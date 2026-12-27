package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/runner"
)

func newTestFSServer(t *testing.T) (*khttp.Server, string) {
	t.Helper()
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "alpha"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "beta", "nested"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "file.txt"), []byte("ignore me"), 0o644)

	cfg := &conf.Config{
		Paths: conf.PathsConfig{
			OutputsDir:       root,
			DefaultOutputDir: root,
			HostOutputRoot:   "./data/outputs",
			ModelsDir:        t.TempDir(),
			UploadsDir:       t.TempDir(),
		},
	}
	mem := data.NewMemoryStore(root, "https://hf-mirror.com", "")
	api := NewAPI(cfg, mem, mem, runner.NewClient("http://127.0.0.1:1", "http://127.0.0.1:2"))
	srv := khttp.NewServer(khttp.Address(":0"))
	api.Register(srv)
	return srv, root
}

func TestListDirsAndTraversalProtection(t *testing.T) {
	srv, root := newTestFSServer(t)

	// 1. Root listing
	req := httptest.NewRequest(http.MethodGet, "/api/v1/fs/dirs", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Root    string `json:"root"`
		Current string `json:"current"`
		Entries []struct {
			Name string `json:"name"`
			Path string `json:"path"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(payload.Entries) != 2 || payload.Entries[0].Name != "alpha" || payload.Entries[1].Name != "beta" {
		t.Fatalf("expected [alpha beta] dirs only, got %+v", payload.Entries)
	}

	// 2. Navigate into beta
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/fs/dirs?path="+filepath.ToSlash(filepath.Join(root, "beta")), nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for subdir, got %d: %s", rec2.Code, rec2.Body.String())
	}

	// 3. Reject traversal
	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/fs/dirs?path="+filepath.ToSlash(filepath.Join(root, "..", "..")), nil)
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on path traversal, got %d: %s", rec3.Code, rec3.Body.String())
	}
}

func TestCreateDirValidation(t *testing.T) {
	srv, root := newTestFSServer(t)

	// Valid mkdir
	body, _ := json.Marshal(map[string]string{"parent": root, "name": "jazz_scores"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/fs/mkdir", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if info, err := os.Stat(filepath.Join(root, "jazz_scores")); err != nil || !info.IsDir() {
		t.Fatalf("expected jazz_scores directory created")
	}

	// Reject invalid names
	for _, bad := range []string{"../evil", "a/b", "a\\b", "..", ""} {
		badBody, _ := json.Marshal(map[string]string{"parent": root, "name": bad})
		r := httptest.NewRequest(http.MethodPost, "/api/v1/fs/mkdir", bytes.NewReader(badBody))
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad name %q, got %d", bad, w.Code)
		}
	}
}
