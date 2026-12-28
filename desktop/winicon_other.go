//go:build !windows

package main

func initWindowsDesktopIdentity() {}

func applyWindowsTaskbarIcon(_ string) {}

func bringMainWindowToFront(_ string) {}
