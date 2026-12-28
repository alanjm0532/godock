//go:build linux

package platform

import (
	"os"
	"path/filepath"

	"github.com/alanjm0532/godock/internal/util"
)

func ChromiumRoots() []BrowserRoot {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, ".config")
	return []BrowserRoot{
		{Browser: util.BrowserChrome, Path: filepath.Join(base, "google-chrome")},
		{Browser: util.BrowserChromium, Path: filepath.Join(base, "chromium")},
		{Browser: util.BrowserEdge, Path: filepath.Join(base, "microsoft-edge")},
	}
}

func SafariBookmarksPath() string { return "" }

func SafariBuiltInBookmarksPath() string { return "" }
