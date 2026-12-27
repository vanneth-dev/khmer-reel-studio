package main

import (
	"os/exec"
	"runtime"
)

func openExternalURL(target string) {
	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("open", target).Start()
	case "windows":
		_ = exec.Command("cmd", "/c", "start", "", target).Start()
	default:
		_ = exec.Command("xdg-open", target).Start()
	}
}
