//go:build !windows && !darwin

package geminiauth

import "os/exec"

func bringProcessWindowToFront(pid int, titleHint string) {}

func isGeminiDesktopAppRunning() bool {
	return false
}

func openDefaultBrowserURL(rawURL string) error {
	cmd := exec.Command("xdg-open", rawURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func openOSPrivacySettings() error {
	return nil
}
