package data

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"strings"

	"github.com/pressly/goose/v3"

	"github.com/noire02qwq/score-maker-hub/backend/migrations"
)

func newGooseProvider(db *sql.DB, dialect string) (*goose.Provider, error) {
	var (
		gooseDialect goose.Dialect
		subFS        fs.FS
		err          error
	)
	switch strings.ToLower(strings.TrimSpace(dialect)) {
	case "sqlite", "sqlite3":
		gooseDialect = goose.DialectSQLite3
		subFS, err = fs.Sub(migrations.SQLiteFS, "sqlite")
	case "mysql":
		gooseDialect = goose.DialectMySQL
		subFS, err = fs.Sub(migrations.MySQLFS, "mysql")
	default:
		return nil, fmt.Errorf("unsupported migration dialect: %s", dialect)
	}
	if err != nil {
		return nil, fmt.Errorf("open embedded migrations for %s: %w", dialect, err)
	}
	return goose.NewProvider(gooseDialect, db, subFS)
}

// RunMigrations applies all pending embedded Goose migrations for the given dialect.
func RunMigrations(ctx context.Context, db *sql.DB, dialect string) error {
	p, err := newGooseProvider(db, dialect)
	if err != nil {
		return err
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("goose up (%s): %w", dialect, err)
	}
	return nil
}

// MigrateAction runs a named migration action ("up", "down", "status", "version").
func MigrateAction(ctx context.Context, db *sql.DB, dialect, action string) (int64, []*goose.MigrationStatus, error) {
	p, err := newGooseProvider(db, dialect)
	if err != nil {
		return 0, nil, err
	}
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "up":
		if _, err := p.Up(ctx); err != nil {
			return 0, nil, fmt.Errorf("goose up (%s): %w", dialect, err)
		}
		ver, err := p.GetDBVersion(ctx)
		return ver, nil, err
	case "down":
		if _, err := p.Down(ctx); err != nil {
			return 0, nil, fmt.Errorf("goose down (%s): %w", dialect, err)
		}
		ver, err := p.GetDBVersion(ctx)
		return ver, nil, err
	case "status":
		statuses, err := p.Status(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("goose status (%s): %w", dialect, err)
		}
		ver, _ := p.GetDBVersion(ctx)
		return ver, statuses, nil
	case "version":
		ver, err := p.GetDBVersion(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("goose version (%s): %w", dialect, err)
		}
		return ver, nil, nil
	default:
		return 0, nil, fmt.Errorf("unsupported migrate action: %s (expected up|down|status|version)", action)
	}
}
