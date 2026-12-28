package util

import (
	"os"
	"path/filepath"
	"strings"
)

type BrowserRoot struct {
	Browser Browser
	Path    string
}

// SafariBuiltInBookmarksPath returns the localized Safari seed bookmarks on macOS.
func SafariBuiltInBookmarksPath() string {
	if !IsDarwin() {
		return ""
	}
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

func (root BrowserRoot) BookmarkPaths() []string {
	paths, _ := filepath.Glob(filepath.Join(root.Path, "*", "Bookmarks"))
	defaultPath := filepath.Join(root.Path, "Bookmarks")
	if _, err := os.Stat(defaultPath); err == nil {
		paths = append(paths, defaultPath)
	}
	return paths
}
