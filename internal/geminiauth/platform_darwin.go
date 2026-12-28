//go:build darwin

package geminiauth

import (
	"fmt"
	"os/exec"
	"strings"
)

func bringProcessWindowToFront(pid int, titleHint string) {
	if pid > 0 {
		script := fmt.Sprintf(`tell application "System Events" to set frontmost of (first process whose unix id is %d) to true`, pid)
		_ = exec.Command("osascript", "-e", script).Run()
		return
	}
	hint := strings.TrimSpace(titleHint)
	if hint != "" {
		script := fmt.Sprintf(`tell application %q to activate`, hint)
		_ = exec.Command("osascript", "-e", script).Run()
	}
}

func isGeminiDesktopAppRunning() bool {
	err := exec.Command("pgrep", "-xi", "Gemini").Run()
	return err == nil
}

func openDefaultBrowserURL(rawURL string) error {
	cmd := exec.Command("open", rawURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}
