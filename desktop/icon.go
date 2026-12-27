package main

import (
	_ "embed"
	"runtime"
)

//go:embed build/trayicon.png
var embeddedDarwinTrayIconPNG []byte

//go:embed build/trayicon_color.png
var embeddedColorTrayIconPNG []byte

//go:embed build/appicon.png
var embeddedAppIconPNG []byte

func buildTrayIconPNG() []byte {
	if runtime.GOOS == "darwin" {
		return embeddedDarwinTrayIconPNG
	}
	return embeddedColorTrayIconPNG
}

func buildAppIconPNG() []byte {
	return embeddedAppIconPNG
}
