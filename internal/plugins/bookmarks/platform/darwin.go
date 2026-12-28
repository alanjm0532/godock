//go:build darwin

package platform

import (
	"os"
	"path/filepath"
	"strings"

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

func SafariBuiltInBookmarksPath() string {
	locales := []string{"CN", "en"}
	if locale := os.Getenv("AppleLocale"); locale != "" {
		locale = strings.ReplaceAll(strings.Split(locale, "@")[0], "-", "_")
		switch {
		case strings.HasPrefix(locale, "en_GB"):
			locales = []string{"GB", "en"}
		case strings.HasPrefix(locale, "en"):
			locales = []string{"en", "GB"}
		}
	}
	for _, locale := range locales {
		path := filepath.Join("/Applications/Safari.app/Contents/Resources", "BuiltInBookmarks_"+locale+".plist")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
