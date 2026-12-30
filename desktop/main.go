package main

import (
	"context"
	"embed"
	"log"
	"os"

	"khmer-reel-studio/go/pkg/studioapp"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/src
var assets embed.FS

func main() {
	initWindowsDesktopIdentity()
	studioRoot := resolveStudioRoot()
	_ = os.Chdir(studioRoot)

	httpSrv, studioHandler, studioURL, err := studioapp.StartBackground()
	if err != nil {
		log.Fatalf("failed to start Khmer Reel Studio backend: %v", err)
	}

	app := &DesktopApp{
		studioRoot: studioRoot,
		studioURL:  studioURL,
		httpSrv:    httpSrv,
	}

	err = wails.Run(&options.App{
		Title:             "Khmer Reel Studio",
		Width:             1360,
		Height:            880,
		MinWidth:          960,
		MinHeight:         640,
		DisableResize:     false,
		WindowStartState:  options.Maximised,
		HideWindowOnClose: false,
		OnBeforeClose: func(ctx context.Context) (prevent bool) {
			if studioapp.BackgroundRunningEnabled() {
				wailsRuntime.WindowHide(ctx)
				return true
			}
			return false
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "khmer-reel-studio-desktop-v1",
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
				app.showWindow()
			},
		},
		Menu: app.buildAppMenu(),
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: studioHandler,
		},
		BackgroundColour: &options.RGBA{R: 248, G: 250, B: 252, A: 1},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnShutdown: func(_ context.Context) {
			app.forceQuit()
		},
		Bind: []interface{}{
			app,
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarDefault(),
			About: &mac.AboutInfo{
				Title:   "Khmer Reel Studio",
				Message: "Local AI Video, Khmer Voice TTS & Publishing Studio",
				Icon:    buildAppIconPNG(),
			},
		},
		Windows: &windows.Options{
			Theme:             windows.Light,
			DisableWindowIcon: false,
		},
		Linux: &linux.Options{
			Icon:                buildAppIconPNG(),
			WindowIsTranslucent: false,
		},
	})

	if err != nil {
		log.Fatalf("desktop runtime error: %v", err)
	}
}
