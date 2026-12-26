package main

import (
	"context"
	"flag"
	"log"
	"os"
	"time"

	"github.com/go-kratos/kratos/v2"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/conf"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/data"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/runner"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/server"
	"github.com/noire02qwq/score-maker-hub/backend/pkg/service"
)

func main() {
	cfgPath := flag.String("conf", "configs/config.yaml", "config file path")
	flag.Parse()

	cfg, err := conf.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// 确保基础数据目录存在
	for _, dir := range []string{cfg.Paths.UploadsDir, cfg.Paths.OutputsDir, cfg.Paths.ModelsDir} {
		_ = os.MkdirAll(dir, 0o755)
	}

	var taskRepo data.TaskRepo
	var settingRepo data.SettingRepo

	switch cfg.Storage.Mode {
	case "memory":
		mem := data.NewMemoryStore(cfg.Paths.DefaultOutputDir, cfg.HF.Endpoint, cfg.HF.Token)
		taskRepo = mem
		settingRepo = mem
		log.Printf("[backend] storage mode: memory (mock/dev)")
	default:
		mysqlStore, err := data.NewMySQLStore(cfg.Storage.MySQLDSN)
		if err != nil {
			log.Fatalf("init mysql: %v", err)
		}
		defer func() { _ = mysqlStore.Close() }()
		taskRepo = mysqlStore
		settingRepo = mysqlStore
		log.Printf("[backend] storage mode: mysql")
	}

	runners := runner.NewClient(cfg.Runtimes.BandURL, cfg.Runtimes.PianoURL)
	api := service.NewAPI(cfg, taskRepo, settingRepo, runners)
	rctx, rcancel := context.WithTimeout(context.Background(), 5*time.Second)
	if n, err := api.Scheduler().Recover(rctx); err == nil && n > 0 {
		log.Printf("[backend] recovered %d interrupted running task(s) back to draft", n)
	}
	rcancel()
	defer api.Scheduler().Close()
	httpSrv := server.NewHTTPServer(cfg, api)

	app := kratos.New(
		kratos.Name("score-maker-hub-backend"),
		kratos.Server(httpSrv),
	)
	log.Printf("[backend] listening on %s", cfg.Server.HTTPAddr)
	if err := app.Run(); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
