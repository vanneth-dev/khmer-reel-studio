//go:build windows

package main

import (
	"runtime"
	"sync/atomic"

	"khmer-reel-studio/go/pkg/studioapp"

	"fyne.io/systray"
)

var windowsTrayRunning atomic.Bool

func (a *DesktopApp) startTray(onShow func(), onCheckUpdate func(), onRestart func(), onQuit func()) {
	if !windowsTrayRunning.CompareAndSwap(false, true) {
		return
	}

	onReady := func() {
		if len(embeddedWindowsTrayIconICO) > 0 {
			systray.SetIcon(embeddedWindowsTrayIconICO)
		}
		systray.SetTitle("Khmer Reel Studio")
		systray.SetTooltip("Khmer Reel Studio")

		mOpen := systray.AddMenuItem("Open Khmer Reel Studio", "Show the desktop studio window")
		mBrowser := systray.AddMenuItem("Open in Web Browser", "Open the local web portal in your browser")
		systray.AddSeparator()

		mAutoStart := systray.AddMenuItemCheckbox(
			"Auto-Start on Login",
			"Start Khmer Reel Studio automatically when Windows starts",
			studioapp.AutoStartEnabled(a.studioRoot),
		)
		mUpdate := systray.AddMenuItem("Check for Updates ("+studioapp.AppVersion()+")", "Check for a newer version")
		mRestart := systray.AddMenuItem("Restart Khmer Reel Studio", "Restart Khmer Reel Studio")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit Khmer Reel Studio", "Close Khmer Reel Studio")

		go func() {
			for {
				select {
				case <-mOpen.ClickedCh:
					onShow()
				case <-mBrowser.ClickedCh:
					openExternalURL(a.studioURL)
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

	go func() {
		runtime.LockOSThread()
		systray.Run(onReady, func() {
			windowsTrayRunning.Store(false)
		})
	}()
}

func stopTray() {
	if windowsTrayRunning.CompareAndSwap(true, false) {
		systray.Quit()
	}
}
