//go:build darwin && !cgo

package main

func (a *DesktopApp) startTray(onShow func(), onCheckUpdate func(), onRestart func(), onQuit func()) {
}

func stopTray() {}
