package main

import (
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

func main() {
	assets, err := frontendDistFS()
	if err != nil {
		log.Fatalf("load embedded frontend assets: %v", err)
	}

	app := NewDefaultApp()

	if err := wails.Run(&options.App{
		Title:     "Score Maker Hub",
		Width:     1280,
		Height:    820,
		MinWidth:  1024,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
	}); err != nil {
		log.Fatalf("wails run: %v", err)
	}
}
