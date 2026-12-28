//go:build linux

package platform

import (
	"os"
	"path/filepath"
)

func ChromiumRoots() []BrowserRoot {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, ".config")
	return []BrowserRoot{
		{Name: "Chrome", Path: filepath.Join(base, "google-chrome")},
		{Name: "Chromium", Path: filepath.Join(base, "chromium")},
		{Name: "Edge", Path: filepath.Join(base, "microsoft-edge")},
	}
}

func SafariBookmarksPath() string { return "" }
