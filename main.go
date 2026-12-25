package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed web/*
var frontend embed.FS

type Desktop struct {
	ctx     context.Context
	mu      sync.Mutex
	manager manager
}

type actionResult struct {
	State   state
	Message string
}

func (app *Desktop) Snapshot() state {
	app.mu.Lock()
	defer app.mu.Unlock()
	return app.manager.state()
}

func (app *Desktop) Action(req request) (actionResult, error) {
	if !app.mu.TryLock() {
		return actionResult{}, fmt.Errorf("Another operation is in progress.")
	}
	defer app.mu.Unlock()
	message, err := app.manager.act(req)
	if err != nil {
		return actionResult{}, err
	}
	return actionResult{app.manager.state(), message}, nil
}

func (app *Desktop) ChooseFolder() (string, error) {
	app.mu.Lock()
	game := app.manager.game
	app.mu.Unlock()
	return runtime.OpenDirectoryDialog(app.ctx, runtime.OpenDialogOptions{
		Title: "Select your Elden Ring folder", DefaultDirectory: game,
	})
}

func main() {
	app := &Desktop{manager: manager{roots: steamRoots()}}
	if games := discover(app.manager.roots); len(games) > 0 {
		app.manager.game = games[0].Dir
	}
	assets, err := fs.Sub(frontend, "web")
	if err != nil {
		log.Fatal(err)
	}
	icon, err := fs.ReadFile(assets, "logo.png")
	if err != nil {
		log.Fatal(err)
	}
	err = wails.Run(&options.App{
		Title: "ER Seamless Manager",
		Width: 1060, Height: 760, MinWidth: 680, MinHeight: 540,
		BackgroundColour: options.NewRGB(12, 14, 19),
		Linux:            &linux.Options{Icon: icon, ProgramName: "er-seamless-manager", WebviewGpuPolicy: linux.WebviewGpuPolicyNever},
		AssetServer:      &assetserver.Options{Assets: assets},
		Bind:             []interface{}{app},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		OnBeforeClose: func(context.Context) bool {
			if !app.mu.TryLock() {
				return true
			}
			app.mu.Unlock()
			return false
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
