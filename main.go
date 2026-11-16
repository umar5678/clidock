// clidock is a desktop chat app that talks to the agent CLI already on your
// machine. main is the composition root: the one place that knows every
// concrete part. It builds them, joins them through the ports in
// internal/core, and opens the window.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"clidock/internal/chat"
	"clidock/internal/core"
	"clidock/internal/desktop"
	"clidock/internal/providers/claude"
	"clidock/internal/providers/codex"
	"clidock/internal/storage/fsstore"
)

//go:embed all:frontend/dist
var assets embed.FS

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func main() {
	dataDir, err := dataDir()
	if err != nil {
		log.Fatal(err)
	}
	store, err := fsstore.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	workspace := filepath.Join(dataDir, "workspace")
	if err := os.MkdirAll(workspace, 0o700); err != nil {
		log.Fatal(err)
	}

	app := desktop.New(dataDir)
	app.SetService(chat.New(chat.Config{
		Store: store,
		// To add a CLI, write an adapter for core.Agent and add it here.
		Agents:           []core.Agent{claude.New(), codex.New()},
		Sink:             app,
		Clock:            systemClock{},
		Policy:           core.DefaultPolicy(),
		DefaultWorkspace: workspace,
	}))

	err = wails.Run(&options.App{
		Title:            "Clidock",
		Width:            1180,
		Height:           780,
		MinWidth:         720,
		MinHeight:        480,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 250, G: 250, B: 249, A: 255},
		OnStartup:        app.Startup,
		OnShutdown:       app.Shutdown,
		Bind:             []any{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// dataDir is CLIDOCK_HOME, or clidock under the user's config folder.
func dataDir() (string, error) {
	if dir := os.Getenv("CLIDOCK_HOME"); dir != "" {
		return dir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "clidock"), nil
}
