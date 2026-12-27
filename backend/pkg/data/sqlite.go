package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if dbPath == "" {
		dbPath = "./data/score_maker_hub.db"
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file::memory:") {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("sqlite %s: %w", pragma, err)
		}
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) DB() *sql.DB { return s.db }

func (s *SQLiteStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *SQLiteStore) Mode() string { return "sqlite" }

func (s *SQLiteStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

const sqliteTaskSelect = `SELECT id, name, model_id, status, queue_order, input_filename, input_path,
	output_parent_dir, output_dir, model_config_json, progress, stage_text,
	error_message, duration_ms, created_at, updated_at, started_at, finished_at
	FROM tasks`

func (s *SQLiteStore) List(ctx context.Context, statusFilter string) ([]biz.Task, error) {
	query := sqliteTaskSelect
	var args []any
	if statusFilter != "" {
		query += " WHERE status = ?"
		args = append(args, statusFilter)
	}
	query += " ORDER BY COALESCE(queue_order, 2147483647) ASC, created_at DESC"
	return s.queryTasks(ctx, query, args...)
}

func (s *SQLiteStore) ListByTab(ctx context.Context, tab string) ([]biz.Task, error) {
	switch tab {
	case biz.TaskTabDraft:
		return s.queryTasks(ctx, sqliteTaskSelect+" WHERE status = 'draft' ORDER BY updated_at DESC")
	case biz.TaskTabQueue:
		return s.queryTasks(ctx, sqliteTaskSelect+" WHERE status IN ('running', 'queued') ORDER BY (CASE WHEN status = 'running' THEN 0 ELSE 1 END) ASC, COALESCE(queue_order, 2147483647) ASC, created_at ASC")
	case biz.TaskTabCompleted:
		return s.queryTasks(ctx, sqliteTaskSelect+" WHERE status IN ('completed', 'failed') ORDER BY updated_at DESC")
	default:
		return s.queryTasks(ctx, sqliteTaskSelect+" ORDER BY updated_at DESC")
	}
}

func (s *SQLiteStore) Counts(ctx context.Context) (biz.DashboardCounts, error) {
	var c biz.DashboardCounts
	rows, err := s.db.QueryContext(ctx, "SELECT status, COUNT(*) FROM tasks GROUP BY status")
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var cnt int
		if err := rows.Scan(&status, &cnt); err != nil {
			return c, err
		}
		c.All += cnt
		switch biz.TaskStatus(status) {
		case biz.TaskStatusDraft:
			c.Draft += cnt
		case biz.TaskStatusQueued, biz.TaskStatusRunning:
			c.Queue += cnt
		case biz.TaskStatusCompleted, biz.TaskStatusFailed:
			c.Completed += cnt
		}
	}
	return c, rows.Err()
}

func (s *SQLiteStore) MaxQueueOrder(ctx context.Context) (int, error) {
	var maxVal sql.NullInt64
	err := s.db.QueryRowContext(ctx, "SELECT MAX(queue_order) FROM tasks WHERE status = 'queued'").Scan(&maxVal)
	if err != nil || !maxVal.Valid {
		return 0, err
	}
	return int(maxVal.Int64), nil
}

func (s *SQLiteStore) ReorderQueue(ctx context.Context, queuedIDs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, id := range queuedIDs {
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM tasks WHERE id = ?", id).Scan(&status); err != nil {
			return err
		}
		if biz.TaskStatus(status) == biz.TaskStatusRunning {
			return biz.ErrCannotReorderRunning
		}
	}
	now := formatSQLiteTime(time.Now().UTC())
	order := 1
	for _, id := range queuedIDs {
		res, err := tx.ExecContext(ctx, "UPDATE tasks SET queue_order = ?, updated_at = ? WHERE id = ? AND status = 'queued'", order, now, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			order++
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) NextQueued(ctx context.Context) (*biz.Task, error) {
	list, err := s.queryTasks(ctx, sqliteTaskSelect+` WHERE status = 'queued'
		ORDER BY COALESCE(queue_order, 2147483647) ASC, created_at ASC LIMIT 1`)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	cp := list[0]
	return &cp, nil
}

func (s *SQLiteStore) RecoverInterrupted(ctx context.Context) (int, error) {
	now := formatSQLiteTime(time.Now().UTC())
	res, err := s.db.ExecContext(ctx,
		"UPDATE tasks SET status='draft', queue_order=NULL, progress=0, stage_text='服务重启，已退回配置中', updated_at=? WHERE status='running'",
		now,
	)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (s *SQLiteStore) queryTasks(ctx context.Context, query string, args ...any) ([]biz.Task, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]biz.Task, 0)
	for rows.Next() {
		t, err := scanSQLiteTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Get(ctx context.Context, id string) (*biz.Task, error) {
	row := s.db.QueryRowContext(ctx, sqliteTaskSelect+" WHERE id = ?", id)
	t, err := scanSQLiteTask(row)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *SQLiteStore) Create(ctx context.Context, t *biz.Task) error {
	cfgBytes, _ := json.Marshal(t.ModelConfig)
	if len(cfgBytes) == 0 || string(cfgBytes) == "null" {
		cfgBytes = []byte("{}")
	}
	now := time.Now().UTC()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	_, err := s.db.ExecContext(ctx, `INSERT INTO tasks
		(id, name, model_id, status, queue_order, input_filename, input_path,
		 output_parent_dir, output_dir, model_config_json, progress, stage_text,
		 error_message, duration_ms, created_at, updated_at, started_at, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.ModelID, t.Status, t.QueueOrder, t.InputFilename, t.InputPath,
		t.OutputParentDir, t.OutputDir, string(cfgBytes), t.Progress, t.StageText,
		nullStr(t.ErrorMessage), t.DurationMs,
		formatSQLiteTime(t.CreatedAt), formatSQLiteTime(t.UpdatedAt),
		nullSQLiteTime(t.StartedAt), nullSQLiteTime(t.FinishedAt),
	)
	return err
}

func (s *SQLiteStore) Update(ctx context.Context, t *biz.Task) error {
	cfgBytes, _ := json.Marshal(t.ModelConfig)
	if len(cfgBytes) == 0 || string(cfgBytes) == "null" {
		cfgBytes = []byte("{}")
	}
	t.UpdatedAt = time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `UPDATE tasks SET
		name=?, model_id=?, status=?, queue_order=?, input_filename=?, input_path=?,
		output_parent_dir=?, output_dir=?, model_config_json=?, progress=?, stage_text=?,
		error_message=?, duration_ms=?, updated_at=?, started_at=?, finished_at=?
		WHERE id=?`,
		t.Name, t.ModelID, t.Status, t.QueueOrder, t.InputFilename, t.InputPath,
		t.OutputParentDir, t.OutputDir, string(cfgBytes), t.Progress, t.StageText,
		nullStr(t.ErrorMessage), t.DurationMs,
		formatSQLiteTime(t.UpdatedAt), nullSQLiteTime(t.StartedAt), nullSQLiteTime(t.FinishedAt),
		t.ID,
	)
	return err
}

func (s *SQLiteStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", id)
	return err
}

func (s *SQLiteStore) GetAll(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT key, value FROM app_settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Set(ctx context.Context, key, value string) error {
	now := formatSQLiteTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now,
	)
	return err
}

func scanSQLiteTask(sc scanner) (biz.Task, error) {
	var t biz.Task
	var qOrder sql.NullInt64
	var cfgRaw sql.NullString
	var errMsg sql.NullString
	var durMs sql.NullInt64
	var createdRaw, updatedRaw string
	var startedRaw, finishedRaw sql.NullString

	err := sc.Scan(
		&t.ID, &t.Name, &t.ModelID, &t.Status, &qOrder,
		&t.InputFilename, &t.InputPath, &t.OutputParentDir, &t.OutputDir,
		&cfgRaw, &t.Progress, &t.StageText, &errMsg, &durMs,
		&createdRaw, &updatedRaw, &startedRaw, &finishedRaw,
	)
	if err != nil {
		return t, err
	}
	if qOrder.Valid {
		v := int(qOrder.Int64)
		t.QueueOrder = &v
	}
	if cfgRaw.Valid && cfgRaw.String != "" {
		_ = json.Unmarshal([]byte(cfgRaw.String), &t.ModelConfig)
	}
	if errMsg.Valid {
		t.ErrorMessage = errMsg.String
	}
	if durMs.Valid {
		v := durMs.Int64
		t.DurationMs = &v
	}
	t.CreatedAt = parseSQLiteTime(createdRaw)
	t.UpdatedAt = parseSQLiteTime(updatedRaw)
	if startedRaw.Valid && startedRaw.String != "" {
		v := parseSQLiteTime(startedRaw.String)
		if !v.IsZero() {
			t.StartedAt = &v
		}
	}
	if finishedRaw.Valid && finishedRaw.String != "" {
		v := parseSQLiteTime(finishedRaw.String)
		if !v.IsZero() {
			t.FinishedAt = &v
		}
	}
	return t, nil
}

func formatSQLiteTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func nullSQLiteTime(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return formatSQLiteTime(*t)
}

func parseSQLiteTime(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.Parse(layout, s); err == nil {
			return parsed
		}
	}
	return time.Time{}
}
