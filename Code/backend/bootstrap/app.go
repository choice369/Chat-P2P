// Package bootstrap wires configuration, shared infrastructure and backend
// modules, then starts the Wails application.
package bootstrap

import (
	"context"
	"io/fs"
	"log/slog"
	"os"

	"github.com/choice369/Chat-P2P/backend/shared/config"
	apperrors "github.com/choice369/Chat-P2P/backend/shared/errors"
	"github.com/choice369/Chat-P2P/backend/shared/events"
	"github.com/choice369/Chat-P2P/backend/shared/logger"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// Version is the application version shown in the UI and release builds.
const Version = "0.1.0"

// Dependencies holds the shared runtime dependencies created during bootstrap.
type Dependencies struct {
	Config *config.Config
	Logger *slog.Logger
	Events *events.Bus
}

// New loads configuration and initializes the shared dependencies.
//
// TODO: open the database, storage, crypto identity, P2P networking and module
// services here as their branches are merged, keep them on Dependencies so
// they can be bound to App, and close them during shutdown.
func New() (*Dependencies, error) {
	cfg, err := config.Load("")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInvalidInput, "load configuration", err)
	}
	log := logger.New(cfg.LogLevel, os.Stdout)
	bus := events.NewBus()
	return &Dependencies{Config: cfg, Logger: log, Events: bus}, nil
}

// RunOptions configures the Wails runtime.
type RunOptions struct {
	// Assets is the embedded frontend build (frontend/dist).
	Assets fs.FS
	// OnStartup is called once the application is ready.
	OnStartup func(ctx context.Context)
	// OnShutdown is called when the application is closing.
	OnShutdown func(ctx context.Context)
	// OnBeforeClose is called before the frontend window closes.
	OnBeforeClose func(ctx context.Context) bool
}

// Run starts the Wails application with app bound to the frontend.
func Run(app any, opts RunOptions) error {
	if app == nil {
		return apperrors.New(apperrors.CodeInvalidInput, "bootstrap: app is nil")
	}
	if opts.Assets == nil {
		return apperrors.New(apperrors.CodeInvalidInput, "bootstrap: assets are required")
	}
	return wails.Run(&options.App{
		Title:         "Chat-P2P",
		Width:         1200,
		Height:        800,
		MinWidth:      960,
		MinHeight:     640,
		AssetServer:   &assetserver.Options{Assets: opts.Assets},
		OnStartup:     opts.OnStartup,
		OnShutdown:    opts.OnShutdown,
		OnBeforeClose: opts.OnBeforeClose,
		Bind:          []any{app},
	})
}
