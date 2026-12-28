package chromium

import (
	"sort"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
	"github.com/alanjm0532/godock/internal/util"
)

type Source struct {
	Browser util.Browser
	Path    string
}

func Discover() []Source {
	var sources []Source
	for _, root := range platform.ChromiumRoots() {
		for _, path := range root.BookmarkPaths() {
			sources = append(sources, Source{Browser: root.Browser, Path: path})
		}
	}
	sort.SliceStable(sources, func(i, j int) bool { return sources[i].Path < sources[j].Path })
	return sources
}
