// Volley is a fast, local API testing client. This file is only the desktop
// shell: it creates the Wails window, embeds the built React UI and binds the
// Go backend (backend/api) so the UI can call it.
package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"volley/backend/api"
	"volley/backend/importers"
	"volley/backend/scripting"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed CHANGELOG.md
var changelog string

// version is overridden at release time with -ldflags "-X main.version=...".
var version = "0.1.0"

// ctxBox lets the backend callbacks use the Wails context once it exists.
type ctxBox struct{ ctx context.Context }

func main() {
	var wctx atomic.Pointer[ctxBox]

	importers.YAMLToJSON = yamlToJSON

	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	svc, err := api.New(api.Options{
		Version:          version,
		Changelog:        changelog,
		ConfigDir:        filepath.Join(configDir, "Volley"),
		DefaultWorkspace: filepath.Join(home, "Volley"),
		Scripter:         scripting.New(),
		Emit: func(name string, data any) {
			if b := wctx.Load(); b != nil {
				runtime.EventsEmit(b.ctx, name, data)
			}
		},
		Quit: func() {
			if b := wctx.Load(); b != nil {
				runtime.Quit(b.ctx)
			}
		},
		OpenURL: func(url string) error {
			if b := wctx.Load(); b != nil {
				runtime.BrowserOpenURL(b.ctx, url)
			}
			return nil
		},
	})
	if err != nil {
		log.Fatalf("volley: cannot start the backend: %v", err)
	}

	err = wails.Run(&options.App{
		Title:            "Volley",
		Width:            1360,
		Height:           860,
		MinWidth:         960,
		MinHeight:        620,
		BackgroundColour: &options.RGBA{R: 11, G: 15, B: 13, A: 1},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(ctx context.Context) { wctx.Store(&ctxBox{ctx: ctx}) },
		OnShutdown:       func(ctx context.Context) { svc.Shutdown() },
		Bind:             []interface{}{svc},
	})
	if err != nil {
		log.Fatalf("volley: %v", err)
	}
}
