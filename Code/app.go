package main

import (
	"context"
	"sync"

	"github.com/choice369/Chat-P2P/backend/bootstrap"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the root application struct bound to the frontend through Wails.
type App struct {
	deps *bootstrap.Dependencies

	mu             sync.Mutex
	unsubscribeAll func()
}

// NewApp creates a new App instance using the dependencies wired by bootstrap.
func NewApp(deps *bootstrap.Dependencies) *App {
	return &App{deps: deps}
}

// AppInfo is the application metadata exposed to the frontend.
type AppInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// GetAppInfo returns basic application metadata for the frontend.
func (a *App) GetAppInfo() AppInfo {
	return AppInfo{Name: "Chat-P2P", Version: bootstrap.Version}
}

// startup forwards backend events to the frontend and logs the configuration.
func (a *App) startup(ctx context.Context) {
	if a.deps == nil {
		return
	}
	if a.deps.Events != nil {
		unsubscribe := a.deps.Events.SubscribeAll(func(topic string, payload any) {
			runtime.EventsEmit(ctx, topic, payload)
		})
		a.mu.Lock()
		a.unsubscribeAll = unsubscribe
		a.mu.Unlock()
	}
	if a.deps.Logger != nil && a.deps.Config != nil {
		a.deps.Logger.Info("application started",
			"version", bootstrap.Version,
			"listenPort", a.deps.Config.ListenPort,
			"discoveryPort", a.deps.Config.DiscoveryPort,
			"dataDir", a.deps.Config.DataDir,
		)
	}
}

// beforeClose allows the window to close. TODO: confirm active file transfers.
func (a *App) beforeClose(_ context.Context) bool {
	return false
}

// shutdown unsubscribes from the event bus and releases resources.
func (a *App) shutdown(_ context.Context) {
	a.mu.Lock()
	unsubscribe := a.unsubscribeAll
	a.unsubscribeAll = nil
	a.mu.Unlock()
	if unsubscribe != nil {
		unsubscribe()
	}
	// TODO: close networking, modules and database from a.deps as they are merged.
	if a.deps != nil && a.deps.Logger != nil {
		a.deps.Logger.Info("application stopped")
	}
}
