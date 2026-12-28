//go:build darwin

package util

import (
	"os"
	"path/filepath"
)

func ChromiumRoots() []BrowserRoot {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, "Library", "Application Support")
	return []BrowserRoot{
		{Browser: BrowserChrome, Path: filepath.Join(base, "Google", "Chrome")},
		{Browser: BrowserEdge, Path: filepath.Join(base, "Microsoft Edge")},
	}
}

func SafariBookmarksPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Safari", "Bookmarks.plist")
}
