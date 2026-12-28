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
		{Name: "Chrome", Path: filepath.Join(base, "Google", "Chrome"), IconPath: browserIconPath("Chrome")},
		{Name: "Edge", Path: filepath.Join(base, "Microsoft Edge"), IconPath: browserIconPath("Edge")},
	}
}

func SafariBookmarksPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Safari", "Bookmarks.plist")
}

func BrowserIconPath(name string) string { return browserIconPath(name) }

func browserIconPath(name string) string {
	var app string
	switch name {
	case "Chrome":
		app = "Google Chrome.app"
	case "Edge":
		app = "Microsoft Edge.app"
	case "Chromium":
		app = "Chromium.app"
	case "Safari":
		app = "Safari.app"
	}
	applications := []string{"/Applications"}
	if home, err := os.UserHomeDir(); err == nil {
		applications = append(applications, filepath.Join(home, "Applications"))
	}
	for _, base := range applications {
		path := filepath.Join(base, app)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
