//go:build windows

package platform

import (
	"os"
	"path/filepath"
)

func ChromiumRoots() []BrowserRoot {
	base := os.Getenv("LOCALAPPDATA")
	return []BrowserRoot{
		{Name: "Chrome", Path: filepath.Join(base, "Google", "Chrome", "User Data")},
		{Name: "Edge", Path: filepath.Join(base, "Microsoft", "Edge", "User Data")},
	}
}

func SafariBookmarksPath() string { return "" }
