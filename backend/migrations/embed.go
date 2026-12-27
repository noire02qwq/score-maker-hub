package migrations

import "embed"

//go:embed mysql/*.sql
var MySQLFS embed.FS

//go:embed sqlite/*.sql
var SQLiteFS embed.FS
