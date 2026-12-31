package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:dist
var assets embed.FS

const windowWidth, windowHeight = 1080, 768

func main() {
	root, err := os.UserCacheDir()
	if err != nil {
		log.Fatal(err)
	}
	app := &App{dir: filepath.Join(root, "ChromiumAlpha")}
	app.exe = filepath.Join(app.dir, "159.0.8154.112", "chrome-win64", "chrome.exe")
	if err = os.MkdirAll(app.dir, 0700); err != nil {
		log.Fatal(err)
	}
	wv := filepath.Join(app.dir, "WebView2", "Microsoft.WebView2.FixedVersionRuntime.159.0.4402.78.x64")
	if _, err := os.Stat(filepath.Join(wv, "msedgewebview2.exe")); os.IsNotExist(err) {
		wv = ""
	}
	if err = wails.Run(desktopOptions(app, wv)); err != nil {
		log.Fatal(err)
	}
}

func desktopOptions(app *App, wv string) *options.App {
	var window context.Context
	return &options.App{
		Windows: &windows.Options{WebviewBrowserPath: wv},
		Title:   "ChromiumAlpha", Width: windowWidth, Height: windowHeight,
		MinWidth: windowWidth, MinHeight: windowHeight, Frameless: true,
		AssetServer: &assetserver.Options{Assets: assets},
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "51a298be-0d60-4458-b1a5-81d9a56672ed",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { runtime.WindowUnminimise(window); runtime.WindowShow(window) }},
		OnStartup: func(ctx context.Context) {
			window = ctx
			app.clientHandle = func() uintptr {
				return visibleWindow(uint32(os.Getpid()), "wailsWindow")
			}
			app.showClient = func(show bool) {
				if show {
					runtime.WindowShow(ctx)
				} else {
					runtime.WindowHide(ctx)
				}
			}
			app.emit = func(event string, data any) { runtime.EventsEmit(ctx, event, data) }
		},
		OnShutdown: func(context.Context) { app.shutdown() },
		Bind:       []interface{}{app},
	}
}
