package main

import (
	"embed"
	"log"

	"github.com/choice369/Chat-P2P/backend/bootstrap"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	deps, err := bootstrap.New()
	if err != nil {
		log.Fatal(err)
	}

	app := NewApp(deps)
	err = bootstrap.Run(app, bootstrap.RunOptions{
		Assets:        assets,
		OnStartup:     app.startup,
		OnShutdown:    app.shutdown,
		OnBeforeClose: app.beforeClose,
	})
	if err != nil {
		log.Fatal(err)
	}
}
