package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(dsn string) (*MySQLStore, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	return &MySQLStore{db: db}, nil
}

func (s *MySQLStore) DB() *sql.DB { return s.db }

func (s *MySQLStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *MySQLStore) Mode() string { return "mysql" }

func (s *MySQLStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *MySQLStore) List(ctx context.Context, statusFilter string) ([]biz.Task, error) {
	query := `SELECT id, name, model_id, status, queue_order, input_filename, input_path,
		output_parent_dir, output_dir, model_config_json, progress, stage_text,
		error_message, duration_ms, created_at, updated_at, started_at, finished_at
		FROM tasks`
	var args []any
	if statusFilter != "" {
		query += " WHERE status = ?"
		args = append(args, statusFilter)
	}
	query += " ORDER BY COALESCE(queue_order, 2147483647) ASC, created_at DESC"
	return s.queryTasks(ctx, query, args...)
}

func (s *MySQLStore) ListByTab(ctx context.Context, tab string) ([]biz.Task, error) {
	base := `SELECT id, name, model_id, status, queue_order, input_filename, input_path,
		output_parent_dir, output_dir, model_config_json, progress, stage_text,
		error_message, duration_ms, created_at, updated_at, started_at, finished_at
		FROM tasks`
	switch tab {
	case biz.TaskTabDraft:
		return s.queryTasks(ctx, base+" WHERE status = 'draft' ORDER BY updated_at DESC")
	case biz.TaskTabQueue:
		return s.queryTasks(ctx, base+" WHERE status IN ('running', 'queued') ORDER BY (status = 'running') DESC, COALESCE(queue_order, 2147483647) ASC, created_at ASC")
	case biz.TaskTabCompleted:
		return s.queryTasks(ctx, base+" WHERE status IN ('completed', 'failed') ORDER BY updated_at DESC")
	default:
		return s.queryTasks(ctx, base+" ORDER BY updated_at DESC")
	}
}

func (s *MySQLStore) Counts(ctx context.Context) (biz.DashboardCounts, error) {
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

func (s *MySQLStore) MaxQueueOrder(ctx context.Context) (int, error) {
	var maxVal sql.NullInt64
	err := s.db.QueryRowContext(ctx, "SELECT MAX(queue_order) FROM tasks WHERE status = 'queued'").Scan(&maxVal)
	if err != nil || !maxVal.Valid {
		return 0, err
	}
	return int(maxVal.Int64), nil
}

func (s *MySQLStore) ReorderQueue(ctx context.Context, queuedIDs []string) error {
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
	order := 1
	for _, id := range queuedIDs {
		res, err := tx.ExecContext(ctx, "UPDATE tasks SET queue_order = ? WHERE id = ? AND status = 'queued'", order, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			order++
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) NextQueued(ctx context.Context) (*biz.Task, error) {
	list, err := s.queryTasks(ctx, `SELECT id, name, model_id, status, queue_order, input_filename, input_path,
		output_parent_dir, output_dir, model_config_json, progress, stage_text,
		error_message, duration_ms, created_at, updated_at, started_at, finished_at
		FROM tasks WHERE status = 'queued'
		ORDER BY COALESCE(queue_order, 2147483647) ASC, created_at ASC LIMIT 1`)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	cp := list[0]
	return &cp, nil
}

func (s *MySQLStore) RecoverInterrupted(ctx context.Context) (int, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE tasks SET status='draft', queue_order=NULL, progress=0, stage_text='服务重启，已退回配置中' WHERE status='running'")
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (s *MySQLStore) queryTasks(ctx context.Context, query string, args ...any) ([]biz.Task, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]biz.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *MySQLStore) Get(ctx context.Context, id string) (*biz.Task, error) {
	query := `SELECT id, name, model_id, status, queue_order, input_filename, input_path,
		output_parent_dir, output_dir, model_config_json, progress, stage_text,
		error_message, duration_ms, created_at, updated_at, started_at, finished_at
		FROM tasks WHERE id = ?`
	row := s.db.QueryRowContext(ctx, query, id)
	t, err := scanTask(row)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *MySQLStore) Create(ctx context.Context, t *biz.Task) error {
	cfgBytes, _ := json.Marshal(t.ModelConfig)
	if len(cfgBytes) == 0 || string(cfgBytes) == "null" {
		cfgBytes = []byte("{}")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO tasks
		(id, name, model_id, status, queue_order, input_filename, input_path,
		 output_parent_dir, output_dir, model_config_json, progress, stage_text,
		 error_message, duration_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.ModelID, t.Status, t.QueueOrder, t.InputFilename, t.InputPath,
		t.OutputParentDir, t.OutputDir, string(cfgBytes), t.Progress, t.StageText,
		nullStr(t.ErrorMessage), t.DurationMs,
	)
	return err
}

func (s *MySQLStore) Update(ctx context.Context, t *biz.Task) error {
	cfgBytes, _ := json.Marshal(t.ModelConfig)
	if len(cfgBytes) == 0 || string(cfgBytes) == "null" {
		cfgBytes = []byte("{}")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE tasks SET
		name=?, model_id=?, status=?, queue_order=?, input_filename=?, input_path=?,
		output_parent_dir=?, output_dir=?, model_config_json=?, progress=?, stage_text=?,
		error_message=?, duration_ms=?, started_at=?, finished_at=?
		WHERE id=?`,
		t.Name, t.ModelID, t.Status, t.QueueOrder, t.InputFilename, t.InputPath,
		t.OutputParentDir, t.OutputDir, string(cfgBytes), t.Progress, t.StageText,
		nullStr(t.ErrorMessage), t.DurationMs, t.StartedAt, t.FinishedAt, t.ID,
	)
	return err
}

func (s *MySQLStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", id)
	return err
}

func (s *MySQLStore) GetAll(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT `key`, `value` FROM app_settings")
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

func (s *MySQLStore) Set(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO app_settings (`key`, `value`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `value` = VALUES(`value`)",
		key, value,
	)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTask(sc scanner) (biz.Task, error) {
	var t biz.Task
	var qOrder sql.NullInt64
	var cfgRaw sql.NullString
	var errMsg sql.NullString
	var durMs sql.NullInt64
	var startedAt sql.NullTime
	var finishedAt sql.NullTime

	err := sc.Scan(
		&t.ID, &t.Name, &t.ModelID, &t.Status, &qOrder,
		&t.InputFilename, &t.InputPath, &t.OutputParentDir, &t.OutputDir,
		&cfgRaw, &t.Progress, &t.StageText, &errMsg, &durMs,
		&t.CreatedAt, &t.UpdatedAt, &startedAt, &finishedAt,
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
	if startedAt.Valid {
		v := startedAt.Time
		t.StartedAt = &v
	}
	if finishedAt.Valid {
		v := finishedAt.Time
		t.FinishedAt = &v
	}
	return t, nil
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
