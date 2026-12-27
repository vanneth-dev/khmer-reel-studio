package studioapp

import (
	"context"
	"net/http"

	"gemini-tts-studio/go/frontend"
	"gemini-tts-studio/go/internal/autostart"
	"gemini-tts-studio/go/internal/server"
	"gemini-tts-studio/go/internal/updater"
)

func StartBackground() (*http.Server, http.Handler, string, error) {
	return server.StartBackground(frontend.DistFS())
}

func AutoStartEnabled(studioRoot string) bool {
	return autostart.Status(studioRoot).Enabled
}

func EnableAutoStart(studioRoot string) error {
	_, err := autostart.Enable(studioRoot)
	return err
}

func DisableAutoStart(studioRoot string) error {
	_, err := autostart.Disable(studioRoot)
	return err
}

func AppVersion() string {
	return updater.Version
}

func CheckUpdate(ctx context.Context) (current string, latest string, available bool, errMsg string) {
	info := updater.Check(ctx)
	return info.CurrentVersion, info.LatestVersion, info.UpdateAvailable, info.Error
}

func ApplyUpdate(ctx context.Context) error {
	_, err := updater.Apply(ctx)
	return err
}
