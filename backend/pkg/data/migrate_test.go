package data

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noire02qwq/score-maker-hub/backend/migrations"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

func TestSQLiteGooseLifecycle(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer func() { _ = st.Close() }()

	// Up
	ver, _, err := MigrateAction(ctx, st.DB(), "sqlite3", "up")
	if err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	if ver != 2 {
		t.Fatalf("expected version 2 after up, got %d", ver)
	}

	// Verify seed locale is zh-CN
	kv, err := st.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if kv[biz.SettingLocale] != biz.LocaleZhCN {
		t.Fatalf("expected default locale zh-CN, got %q", kv[biz.SettingLocale])
	}

	// Status
	ver, statuses, err := MigrateAction(ctx, st.DB(), "sqlite3", "status")
	if err != nil {
		t.Fatalf("migrate status: %v", err)
	}
	if ver != 2 || len(statuses) != 2 {
		t.Fatalf("expected version 2 and 2 statuses, got ver=%d len=%d", ver, len(statuses))
	}

	// Update locale to en-US, then re-run Up idempotently (must not overwrite)
	if err := st.Set(ctx, biz.SettingLocale, biz.LocaleEnUS); err != nil {
		t.Fatalf("Set locale: %v", err)
	}
	if err := RunMigrations(ctx, st.DB(), "sqlite3"); err != nil {
		t.Fatalf("idempotent RunMigrations: %v", err)
	}
	kv, _ = st.GetAll(ctx)
	if kv[biz.SettingLocale] != biz.LocaleEnUS {
		t.Fatalf("idempotent up overwrote user locale: got %q", kv[biz.SettingLocale])
	}

	// Down (2 -> 1)
	ver, _, err = MigrateAction(ctx, st.DB(), "sqlite3", "down")
	if err != nil {
		t.Fatalf("migrate down 1: %v", err)
	}
	if ver != 1 {
		t.Fatalf("expected version 1 after down, got %d", ver)
	}

	// Down (1 -> 0)
	ver, _, err = MigrateAction(ctx, st.DB(), "sqlite3", "down")
	if err != nil {
		t.Fatalf("migrate down 2: %v", err)
	}
	if ver != 0 {
		t.Fatalf("expected version 0 after second down, got %d", ver)
	}

	// Re-Up (0 -> 2)
	if err := RunMigrations(ctx, st.DB(), "sqlite3"); err != nil {
		t.Fatalf("re-up failed: %v", err)
	}
	ver, _, err = MigrateAction(ctx, st.DB(), "sqlite3", "version")
	if err != nil || ver != 2 {
		t.Fatalf("expected version 2 after re-up, got ver=%d err=%v", ver, err)
	}
}

func TestMySQLEmbeddedMigrationsValid(t *testing.T) {
	expected := []string{"mysql/00001_init.sql", "mysql/00002_add_locale_setting.sql"}
	for _, p := range expected {
		raw, err := fs.ReadFile(migrations.MySQLFS, p)
		if err != nil {
			t.Fatalf("missing embedded migration %s: %v", p, err)
		}
		text := string(raw)
		if !strings.Contains(text, "-- +goose Up") || !strings.Contains(text, "-- +goose Down") {
			t.Fatalf("migration %s missing goose Up/Down markers", p)
		}
	}
}
