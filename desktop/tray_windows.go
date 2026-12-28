//go:build windows

package main

func (a *DesktopApp) startTray(_ func(), _ func(), _ func()) {}

func stopTray() {}
