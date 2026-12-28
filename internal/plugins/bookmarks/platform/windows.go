//go:build windows

package platform

import (
	"os"
	"path/filepath"
)

func ChromiumRoots() []BrowserRoot {
	base := os.Getenv("LOCALAPPDATA")
	return []BrowserRoot{
		{Name: "Chrome", Path: filepath.Join(base, "Google", "Chrome", "User Data"), IconPath: browserIconPath("Chrome")},
		{Name: "Edge", Path: filepath.Join(base, "Microsoft", "Edge", "User Data"), IconPath: browserIconPath("Edge")},
	}
}

func SafariBookmarksPath() string { return "" }

func BrowserIconPath(name string) string { return browserIconPath(name) }

func browserIconPath(name string) string {
	programFiles := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")}
	for _, base := range programFiles {
		var path string
		switch name {
		case "Chrome":
			path = filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe")
		case "Edge":
			path = filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		case "Chromium":
			path = filepath.Join(base, "Chromium", "Application", "chrome.exe")
		}
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
