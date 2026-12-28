package platform

import (
	"os"
	"path/filepath"

	"github.com/alanjm0532/godock/internal/util"
)

type BrowserRoot struct {
	Browser util.Browser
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
