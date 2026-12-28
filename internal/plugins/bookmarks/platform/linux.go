//go:build linux

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
)

func ChromiumRoots() []BrowserRoot {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, ".config")
	return []BrowserRoot{
		{Name: "Chrome", Path: filepath.Join(base, "google-chrome"), IconPath: browserIconPath("Chrome")},
		{Name: "Chromium", Path: filepath.Join(base, "chromium"), IconPath: browserIconPath("Chromium")},
		{Name: "Edge", Path: filepath.Join(base, "microsoft-edge"), IconPath: browserIconPath("Edge")},
	}
}

func SafariBookmarksPath() string { return "" }

func BrowserIconPath(name string) string { return browserIconPath(name) }

func browserIconPath(name string) string {
	commands := map[string][]string{
		"Chrome":   {"google-chrome", "google-chrome-stable"},
		"Chromium": {"chromium", "chromium-browser"},
		"Edge":     {"microsoft-edge", "microsoft-edge-stable"},
	}
	for _, command := range commands[name] {
		if path, err := exec.LookPath(command); err == nil {
			return path
		}
	}
	return ""
}
