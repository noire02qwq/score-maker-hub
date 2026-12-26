package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

func TestRuntimeExecutorStreamsNDJSONAndCancels(t *testing.T) {
	var cancelled atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/internal/execute":
			w.Header().Set("Content-Type", "application/x-ndjson")
			flusher, _ := w.(http.Flusher)
			lines := []string{
				`{"type":"progress","progress":30,"stage":"推理中"}`,
				`{"type":"note_start","index":0,"pitch":64,"start_time":0.1,"instrument":"acoustic_grand_piano"}`,
				`{"type":"note_end","start_event_index":0,"end_time":0.8}`,
				`{"type":"complete"}`,
			}
			for _, l := range lines {
				_, _ = fmt.Fprintln(w, l)
				if flusher != nil {
					flusher.Flush()
				}
			}
		case r.Method == http.MethodPost && r.URL.Path == "/internal/cancel/t-cancel":
			cancelled.Store(true)
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"cancelled": true})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	exec := NewRuntimeExecutor(srv.URL, srv.URL, func(context.Context) (string, string) {
		return "hf_test", "https://hf-mirror.com"
	})

	var events []biz.TaskEvent
	var lastProgress int
	err := exec.ExecuteStream(context.Background(), &biz.Task{
		ID:        "t1",
		ModelID:   biz.ModelMuScriptor,
		InputPath: "/data/uploads/a.wav",
		OutputDir: "/data/outputs/a",
	}, func(p int, _ string) {
		lastProgress = p
	}, func(ev biz.TaskEvent) {
		events = append(events, ev)
	})
	if err != nil {
		t.Fatalf("ExecuteStream failed: %v", err)
	}
	if lastProgress != 30 {
		t.Fatalf("expected progress 30, got %d", lastProgress)
	}
	if len(events) < 2 || events[0].Type != "note_start" || events[1].Type != "note_end" {
		t.Fatalf("unexpected note events: %+v", events)
	}

	// Verify Cancel calls /internal/cancel/{task_id}
	cctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	exec.CancelRemote(cctx, biz.ModelMuScriptor, "t-cancel")
	if !cancelled.Load() {
		t.Fatalf("expected /internal/cancel/t-cancel to be called")
	}
}
