package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
)

func main() {
	cfgPath := flag.String("conf", "configs/config.yaml", "config file path")
	modeFlag := flag.String("mode", "", "database mode: mysql | sqlite (overrides config)")
	dsnFlag := flag.String("dsn", "", "MySQL DSN (overrides config)")
	sqliteFlag := flag.String("sqlite", "", "SQLite file path (overrides config)")
	flag.Parse()

	action := "status"
	if flag.NArg() > 0 {
		action = flag.Arg(0)
	}

	cfg, err := conf.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	mode := *modeFlag
	if mode == "" {
		mode = cfg.Storage.Mode
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var (
		ver      int64
		statuses interface{}
	)

	switch mode {
	case "sqlite", "sqlite3":
		path := *sqliteFlag
		if path == "" {
			path = cfg.Storage.SQLitePath
		}
		st, err := data.NewSQLiteStore(path)
		if err != nil {
			log.Fatalf("open sqlite: %v", err)
		}
		defer func() { _ = st.Close() }()
		v, ss, err := data.MigrateAction(ctx, st.DB(), "sqlite3", action)
		if err != nil {
			log.Fatalf("migrate sqlite %s: %v", action, err)
		}
		ver, statuses = v, ss
	case "mysql":
		dsn := *dsnFlag
		if dsn == "" {
			dsn = cfg.Storage.MySQLDSN
		}
		st, err := data.NewMySQLStore(dsn)
		if err != nil {
			log.Fatalf("open mysql: %v", err)
		}
		defer func() { _ = st.Close() }()
		v, ss, err := data.MigrateAction(ctx, st.DB(), "mysql", action)
		if err != nil {
			log.Fatalf("migrate mysql %s: %v", action, err)
		}
		ver, statuses = v, ss
	default:
		fmt.Fprintf(os.Stderr, "unsupported mode for migrate: %s (expected mysql|sqlite)\n", mode)
		os.Exit(2)
	}

	fmt.Printf("mode=%s action=%s version=%d\n", mode, action, ver)
	if statuses != nil {
		fmt.Printf("%+v\n", statuses)
	}
}
