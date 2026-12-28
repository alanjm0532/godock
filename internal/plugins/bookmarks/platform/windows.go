//go:build windows

package platform

import (
	"os"
	"path/filepath"

	"github.com/alanjm0532/godock/internal/util"
)

func ChromiumRoots() []BrowserRoot {
	base := os.Getenv("LOCALAPPDATA")
	return []BrowserRoot{
		{Browser: util.BrowserChrome, Path: filepath.Join(base, "Google", "Chrome", "User Data")},
		{Browser: util.BrowserEdge, Path: filepath.Join(base, "Microsoft", "Edge", "User Data")},
	}
}

func SafariBookmarksPath() string { return "" }

func SafariBuiltInBookmarksPath() string { return "" }
