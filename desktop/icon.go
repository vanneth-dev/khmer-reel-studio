package main

import (
	_ "embed"
	"runtime"
)

//go:embed build/trayicon.png
var embeddedDarwinTrayIconPNG []byte

//go:embed build/trayicon_color.png
var embeddedColorTrayIconPNG []byte

//go:embed build/windows/icon.ico
var embeddedWindowsTrayIconICO []byte

//go:embed build/appicon.png
var embeddedAppIconPNG []byte

func buildTrayIconPNG() []byte {
	switch runtime.GOOS {
	case "darwin":
		return embeddedDarwinTrayIconPNG
	case "windows":
		return embeddedWindowsTrayIconICO
	default:
		return embeddedColorTrayIconPNG
	}
}

func buildAppIconPNG() []byte {
	return embeddedAppIconPNG
}
