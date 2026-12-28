package main

import (
	"context"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

func main() {
	assets, err := frontendDistFS()
	if err != nil {
		log.Fatalf("load embedded frontend assets: %v", err)
	}

	app := NewDefaultApp()
	logPath, closeLog := setupCrashLogging(app.paths)
	defer closeLog()
	defer recoverAndLog("main")
	if err := app.StartBackend(context.Background(), "127.0.0.1:0"); err != nil {
		log.Printf("[desktop] pre-startup embedded backend failed: %v", err)
	}

	if err := wails.Run(&options.App{
		Logger:    logger.NewFileLogger(logFileLogger(logPath)),
		LogLevel:  logger.INFO,
		Title:     "Score Maker Hub",
		Width:     1280,
		Height:    820,
		MinWidth:  1024,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: app.APIProxyHandler(),
		},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
		Linux: &linux.Options{
			Icon:        appIconPNG,
			ProgramName: "score-maker-hub",
		},
		Mac: &mac.Options{
			About: &mac.AboutInfo{
				Title:   "Score Maker Hub",
				Message: "Multi-model music transcription workbench (v" + AppVersion + ")",
				Icon:    appIconPNG,
			},
		},
	}); err != nil {
		log.Fatalf("wails run: %v", err)
	}
}
