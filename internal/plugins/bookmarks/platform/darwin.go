//go:build darwin

package platform

import (
	"os"
	"path/filepath"
)

func ChromiumRoots() []BrowserRoot {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, "Library", "Application Support")
	return []BrowserRoot{
		{Name: "Chrome", Path: filepath.Join(base, "Google", "Chrome")},
		{Name: "Edge", Path: filepath.Join(base, "Microsoft Edge")},
	}
}

func SafariBookmarksPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Safari", "Bookmarks.plist")
}
