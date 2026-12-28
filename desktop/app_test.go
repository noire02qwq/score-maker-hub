package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestDesktopAppEmbeddedBackendLifecycle(t *testing.T) {
	tmp := t.TempDir()
	paths := ResolveDesktopPaths("windows", filepath.Join(tmp, "bin"), tmp, "", tmp, tmp)
	app := NewApp(paths)

	ctx := context.Background()
	if err := app.StartBackend(ctx, "127.0.0.1:0"); err != nil {
		t.Fatalf("StartBackend: %v", err)
	}
	defer app.Shutdown(ctx)

	base := app.GetApiBase()
	if base == "" {
		t.Fatal("expected non-empty GetApiBase()")
	}

	// StartBackend must be idempotent when already started
	if err := app.StartBackend(ctx, "127.0.0.1:0"); err != nil {
		t.Fatalf("second StartBackend should be idempotent, got: %v", err)
	}
	if app.GetApiBase() != base {
		t.Fatalf("expected apiBase %q to remain unchanged, got %q", base, app.GetApiBase())
	}

	client := &http.Client{Timeout: 3 * time.Second}

	// Verify /api/v1/health reports sqlite mode and ok
	resp, err := client.Get(base + "/api/v1/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from /health, got %d", resp.StatusCode)
	}
	var health struct {
		Storage struct {
			Mode string `json:"mode"`
			OK   bool   `json:"ok"`
		} `json:"storage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health.Storage.Mode != "sqlite" || !health.Storage.OK {
		t.Fatalf("unexpected storage health: %+v", health.Storage)
	}

	// Verify /api/v1/settings returns Goose-seeded locale zh-CN
	resp2, err := client.Get(base + "/api/v1/settings")
	if err != nil {
		t.Fatalf("GET /settings: %v", err)
	}
	defer resp2.Body.Close()
	var settings map[string]any
	if err := json.NewDecoder(resp2.Body).Decode(&settings); err != nil {
		t.Fatal(err)
	}
	if settings["locale"] != "zh-CN" {
		t.Fatalf("expected default locale zh-CN, got %v", settings["locale"])
	}

	// Verify /api/v1/models/weights returns all 7 model weights
	resp3, err := client.Get(base + "/api/v1/models/weights")
	if err != nil {
		t.Fatalf("GET /models/weights: %v", err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from /models/weights, got %d", resp3.StatusCode)
	}
	var weightsPayload struct {
		Weights []map[string]any `json:"weights"`
	}
	if err := json.NewDecoder(resp3.Body).Decode(&weightsPayload); err != nil {
		t.Fatal(err)
	}
	if len(weightsPayload.Weights) != 7 {
		t.Fatalf("expected 7 model weights, got %d", len(weightsPayload.Weights))
	}

	// Verify AssetServer APIProxyHandler serves /api/v1/health and /api/v1/models/weights
	proxy := app.APIProxyHandler()
	for _, route := range []string{"/api/v1/health", "/api/v1/models/weights"} {
		req := httptest.NewRequest(http.MethodGet, route, nil)
		rec := httptest.NewRecorder()
		proxy.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("APIProxyHandler %s returned %d: %s", route, rec.Code, rec.Body.String())
		}
	}

	// Verify diagnostics returns structured report
	diag := app.RunDiagnostics()
	if len(diag.Items) == 0 {
		t.Fatal("expected diagnostics items")
	}
}
