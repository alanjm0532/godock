package util

import (
	"os"
	"path/filepath"
)

type BrowserRoot struct {
	Browser Browser
	Path    string
}

func (root BrowserRoot) BookmarkPaths() []string {
	paths, _ := filepath.Glob(filepath.Join(root.Path, "*", "Bookmarks"))
	defaultPath := filepath.Join(root.Path, "Bookmarks")
	if _, err := os.Stat(defaultPath); err == nil {
		paths = append(paths, defaultPath)
	}
	return paths
}
