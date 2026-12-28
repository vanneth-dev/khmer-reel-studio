//go:build darwin && !cgo

package main

func (a *DesktopApp) startTray(onShow func(), onCheckUpdate func(), onQuit func()) {}

func stopTray() {}
