package main

import (
	"fmt"
	"runtime"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *DesktopApp) navigateTo(route string) {
	if a.ctx == nil {
		return
	}
	target := a.studioURL + route
	wailsRuntime.WindowExecJS(a.ctx, fmt.Sprintf("window.location.href = %q;", target))
}

func (a *DesktopApp) toggleFullscreen() {
	if a.ctx == nil {
		return
	}
	if wailsRuntime.WindowIsFullscreen(a.ctx) {
		wailsRuntime.WindowUnfullscreen(a.ctx)
	} else {
		wailsRuntime.WindowFullscreen(a.ctx)
	}
}

func (a *DesktopApp) reloadWindow() {
	if a.ctx == nil {
		return
	}
	wailsRuntime.WindowReload(a.ctx)
}

func (a *DesktopApp) buildAppMenu() *menu.Menu {
	appMenu := menu.NewMenu()

	if runtime.GOOS == "darwin" {
		appMenu.Append(menu.AppMenu())
	}

	studioMenu := appMenu.AddSubmenu("Studio")
	studioMenu.AddText("New Video", keys.CmdOrCtrl("n"), func(_ *menu.CallbackData) {
		a.navigateTo("/video")
	})
	studioMenu.AddText("Publish Video", keys.CmdOrCtrl("p"), func(_ *menu.CallbackData) {
		a.navigateTo("/publish")
	})
	studioMenu.AddSeparator()
	studioMenu.AddText("Open in Web Browser", keys.CmdOrCtrl("o"), func(_ *menu.CallbackData) {
		openExternalURL(a.studioURL)
	})
	studioMenu.AddText("Quick-Start Guide", nil, func(_ *menu.CallbackData) {
		openExternalURL(a.studioURL + "/docs")
	})
	studioMenu.AddSeparator()
	studioMenu.AddText("Settings & Setup", keys.CmdOrCtrl(","), func(_ *menu.CallbackData) {
		a.navigateTo("/settings")
	})
	studioMenu.AddText("Check for Updates", nil, func(_ *menu.CallbackData) {
		a.navigateTo("/settings")
	})
	studioMenu.AddText("Restart Khmer Reel Studio", nil, func(_ *menu.CallbackData) {
		a.restartApp()
	})
	if runtime.GOOS != "darwin" {
		studioMenu.AddSeparator()
		studioMenu.AddText("Quit Khmer Reel Studio", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
			a.forceQuit()
		})
	}

	appMenu.Append(menu.EditMenu())

	navMenu := appMenu.AddSubmenu("Navigate")
	navMenu.AddText("Home", keys.CmdOrCtrl("1"), func(_ *menu.CallbackData) {
		a.navigateTo("/")
	})
	navMenu.AddText("Video", keys.CmdOrCtrl("2"), func(_ *menu.CallbackData) {
		a.navigateTo("/video")
	})
	navMenu.AddText("Publish", keys.CmdOrCtrl("3"), func(_ *menu.CallbackData) {
		a.navigateTo("/publish")
	})
	navMenu.AddText("Calendar", keys.CmdOrCtrl("4"), func(_ *menu.CallbackData) {
		a.navigateTo("/calendar")
	})
	navMenu.AddText("Autopilot", keys.CmdOrCtrl("5"), func(_ *menu.CallbackData) {
		a.navigateTo("/automation")
	})
	navMenu.AddText("Library", keys.CmdOrCtrl("6"), func(_ *menu.CallbackData) {
		a.navigateTo("/projects")
	})
	navMenu.AddText("Voice TTS", keys.CmdOrCtrl("7"), func(_ *menu.CallbackData) {
		a.navigateTo("/voice")
	})
	navMenu.AddText("AI Research", keys.CmdOrCtrl("8"), func(_ *menu.CallbackData) {
		a.navigateTo("/research")
	})

	viewMenu := appMenu.AddSubmenu("View")
	var fsAccel *keys.Accelerator
	if runtime.GOOS == "darwin" {
		fsAccel = keys.Combo("f", keys.ControlKey, keys.CmdOrCtrlKey)
	} else {
		fsAccel = keys.Key("F11")
	}
	viewMenu.AddText("Toggle Full Screen", fsAccel, func(_ *menu.CallbackData) {
		a.toggleFullscreen()
	})
	viewMenu.AddText("Reload Studio", keys.CmdOrCtrl("r"), func(_ *menu.CallbackData) {
		a.reloadWindow()
	})
	viewMenu.AddSeparator()
	viewMenu.AddText("Reset Window Size", nil, func(_ *menu.CallbackData) {
		if a.ctx != nil {
			if wailsRuntime.WindowIsFullscreen(a.ctx) {
				wailsRuntime.WindowUnfullscreen(a.ctx)
			}
			wailsRuntime.WindowSetSize(a.ctx, 1360, 880)
			wailsRuntime.WindowCenter(a.ctx)
		}
	})

	if runtime.GOOS == "darwin" {
		appMenu.Append(menu.WindowMenu())
	}

	return appMenu
}
