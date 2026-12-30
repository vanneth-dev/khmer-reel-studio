//go:build !darwin && !windows

package main

import (
	"sync/atomic"

	"khmer-reel-studio/go/pkg/studioapp"

	"fyne.io/systray"
)

var linuxTrayRunning atomic.Bool

func (a *DesktopApp) startTray(onShow func(), onCheckUpdate func(), onRestart func(), onQuit func()) {
	if !linuxTrayRunning.CompareAndSwap(false, true) {
		return
	}
	onReady := func() {
		systray.SetIcon(buildTrayIconPNG())
		systray.SetTooltip("Khmer Reel Studio — Running in Background")

		mOpen := systray.AddMenuItem("Open Khmer Reel Studio", "Show the desktop studio window")
		mBrowser := systray.AddMenuItem("Open in Web Browser", "Open the local web portal in your browser")
		mDocs := systray.AddMenuItem("Open Quick-Start Guide", "Open the built-in setup documentation")
		systray.AddSeparator()

		mAutoStart := systray.AddMenuItemCheckbox(
			"Auto-Start on Login",
			"Start Khmer Reel Studio automatically when your computer boots",
			studioapp.AutoStartEnabled(a.studioRoot),
		)
		mUpdate := systray.AddMenuItem("Check for Updates ("+studioapp.AppVersion()+")", "Check for a newer version")
		mRestart := systray.AddMenuItem("Restart Khmer Reel Studio", "Restart Khmer Reel Studio")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit Khmer Reel Studio", "Stop background server and exit")

		go func() {
			for {
				select {
				case <-mOpen.ClickedCh:
					onShow()
				case <-mBrowser.ClickedCh:
					openExternalURL(a.studioURL)
				case <-mDocs.ClickedCh:
					openExternalURL(a.studioURL + "/docs")
				case <-mAutoStart.ClickedCh:
					if mAutoStart.Checked() {
						if err := studioapp.DisableAutoStart(a.studioRoot); err == nil {
							mAutoStart.Uncheck()
						}
					} else {
						if err := studioapp.EnableAutoStart(a.studioRoot); err == nil {
							mAutoStart.Check()
						}
					}
				case <-mUpdate.ClickedCh:
					go onCheckUpdate()
				case <-mRestart.ClickedCh:
					if onRestart != nil {
						go onRestart()
					}
				case <-mQuit.ClickedCh:
					onQuit()
					return
				}
			}
		}()
	}

	systray.Register(onReady, func() {
		linuxTrayRunning.Store(false)
	})
}

func stopTray() {
	if linuxTrayRunning.CompareAndSwap(true, false) {
		systray.Quit()
	}
}
