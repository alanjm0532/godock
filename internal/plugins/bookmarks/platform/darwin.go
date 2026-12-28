//go:build darwin

package platform

import (
	"os"
	"path/filepath"

	"github.com/alanjm0532/godock/internal/util"
)

func ChromiumRoots() []BrowserRoot {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, "Library", "Application Support")
	return []BrowserRoot{
		{Browser: util.BrowserChrome, Path: filepath.Join(base, "Google", "Chrome")},
		{Browser: util.BrowserEdge, Path: filepath.Join(base, "Microsoft Edge")},
	}
}

func SafariBookmarksPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Safari", "Bookmarks.plist")
}
