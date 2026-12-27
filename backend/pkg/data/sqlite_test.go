package data

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

func TestSQLiteStoreCRUDQueueAndSettings(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "sub", "smh.db")
	st, err := NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer func() { _ = st.Close() }()

	if err := RunMigrations(ctx, st.DB(), "sqlite3"); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if st.Mode() != "sqlite" {
		t.Fatalf("expected mode sqlite, got %s", st.Mode())
	}
	if err := st.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}

	// Create tasks
	q1, q2 := 1, 2
	tRun := &biz.Task{ID: "t-run", Name: "run", ModelID: biz.ModelDuET, Status: biz.TaskStatusRunning, ModelConfig: map[string]any{"device": "auto"}}
	tQ1 := &biz.Task{ID: "t-q1", Name: "q1", ModelID: biz.ModelTranskun, Status: biz.TaskStatusQueued, QueueOrder: &q1}
	tQ2 := &biz.Task{ID: "t-q2", Name: "q2", ModelID: biz.ModelByteDance, Status: biz.TaskStatusQueued, QueueOrder: &q2}
	tDraft := &biz.Task{ID: "t-draft", Name: "draft", ModelID: biz.ModelMuScriptor, Status: biz.TaskStatusDraft}
	for _, tk := range []*biz.Task{tRun, tQ1, tQ2, tDraft} {
		if err := st.Create(ctx, tk); err != nil {
			t.Fatalf("Create(%s): %v", tk.ID, err)
		}
	}

	// Get & model config roundtrip
	got, err := st.Get(ctx, "t-run")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ModelConfig["device"] != "auto" || got.CreatedAt.IsZero() {
		t.Fatalf("unexpected task roundtrip: %+v", got)
	}

	// Counts
	counts, err := st.Counts(ctx)
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	if counts.All != 4 || counts.Draft != 1 || counts.Queue != 3 || counts.Completed != 0 {
		t.Fatalf("unexpected counts: %+v", counts)
	}

	// MaxQueueOrder
	maxQ, err := st.MaxQueueOrder(ctx)
	if err != nil || maxQ != 2 {
		t.Fatalf("expected MaxQueueOrder 2, got %d err=%v", maxQ, err)
	}

	// Cannot reorder running task
	if err := st.ReorderQueue(ctx, []string{"t-run", "t-q1"}); !errors.Is(err, biz.ErrCannotReorderRunning) {
		t.Fatalf("expected ErrCannotReorderRunning, got %v", err)
	}

	// Reorder queued tasks
	if err := st.ReorderQueue(ctx, []string{"t-q2", "t-q1"}); err != nil {
		t.Fatalf("ReorderQueue: %v", err)
	}
	next, err := st.NextQueued(ctx)
	if err != nil || next == nil || next.ID != "t-q2" {
		t.Fatalf("expected next queued t-q2, got %+v err=%v", next, err)
	}

	// ListByTab queue puts running first
	queueList, err := st.ListByTab(ctx, biz.TaskTabQueue)
	if err != nil || len(queueList) != 3 || queueList[0].ID != "t-run" || queueList[1].ID != "t-q2" {
		t.Fatalf("unexpected queue tab order: %+v err=%v", queueList, err)
	}

	// RecoverInterrupted
	n, err := st.RecoverInterrupted(ctx)
	if err != nil || n != 1 {
		t.Fatalf("expected 1 recovered task, got %d err=%v", n, err)
	}
	recovered, _ := st.Get(ctx, "t-run")
	if recovered.Status != biz.TaskStatusDraft {
		t.Fatalf("expected recovered status draft, got %s", recovered.Status)
	}

	// Delete
	if err := st.Delete(ctx, "t-draft"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	counts, _ = st.Counts(ctx)
	if counts.All != 3 {
		t.Fatalf("expected 3 tasks after delete, got %d", counts.All)
	}

	// Settings upsert
	if err := st.Set(ctx, biz.SettingTheme, biz.ThemeYamahaMontage); err != nil {
		t.Fatalf("Set theme: %v", err)
	}
	if err := st.Set(ctx, biz.SettingLocale, biz.LocaleEnUS); err != nil {
		t.Fatalf("Set locale: %v", err)
	}
	kv, err := st.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if kv[biz.SettingTheme] != biz.ThemeYamahaMontage || kv[biz.SettingLocale] != biz.LocaleEnUS {
		t.Fatalf("unexpected settings: %+v", kv)
	}
}
