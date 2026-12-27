package main

import (
	"embed"
	"log"
	"os"

	"gemini-tts-studio/go/pkg/studioapp"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/src
var assets embed.FS

func main() {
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
		Width:             1320,
		Height:            860,
		MinWidth:          960,
		MinHeight:         640,
		HideWindowOnClose: true,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: studioHandler,
		},
		BackgroundColour: &options.RGBA{R: 248, G: 250, B: 252, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Fatalf("desktop runtime error: %v", err)
	}
}
