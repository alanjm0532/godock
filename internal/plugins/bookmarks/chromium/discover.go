package chromium

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
)

type Source struct {
	Browser  string
	IconPath string
	Path     string
}

func Discover() []Source {
	var sources []Source
	for _, root := range platform.ChromiumRoots() {
		matches, _ := filepath.Glob(filepath.Join(root.Path, "*", "Bookmarks"))
		for _, path := range matches {
			sources = append(sources, Source{Browser: root.Name, IconPath: root.IconPath, Path: path})
		}
		defaultPath := filepath.Join(root.Path, "Bookmarks")
		if matchesPath(defaultPath, matches) {
			continue
		}
		if fileExists(defaultPath) {
			sources = append(sources, Source{Browser: root.Name, IconPath: root.IconPath, Path: defaultPath})
		}
	}
	sort.SliceStable(sources, func(i, j int) bool { return sources[i].Path < sources[j].Path })
	return sources
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func matchesPath(path string, matches []string) bool {
	for _, match := range matches {
		if match == path {
			return true
		}
	}
	return false
}
