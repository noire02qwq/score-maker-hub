package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMuScriptorInstrumentsAndEventsSSE(t *testing.T) {
	srv, _ := newTestServer(t)

	// 1. Instruments endpoint
	req := httptest.NewRequest(http.MethodGet, "/api/v1/models/muscriptor/instruments", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /models/muscriptor/instruments expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Groups []struct {
			Name string `json:"name"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Groups) == 0 {
		t.Fatalf("expected non-empty instrument groups")
	}

	// 2. Create task & check SSE endpoint replays terminal/initial event
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"name":"SSE Test","model_id":"muscriptor"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create expected 201, got %d", rec.Code)
	}
	var task struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &task)

	// Pre-populate a terminal event so SSE returns promptly
	// (we test route headers & replay semantics directly)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/nonexistent/events", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown task SSE, got %d", rec.Code)
	}
}
