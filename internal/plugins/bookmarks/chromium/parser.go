package chromium

import (
	"encoding/json"
	"os"
	"sort"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
)

type bookmarkNode struct {
	Type     string         `json:"type"`
	Name     string         `json:"name"`
	URL      string         `json:"url"`
	Children []bookmarkNode `json:"children"`
}

type bookmarkFile struct {
	Roots map[string]bookmarkNode `json:"roots"`
}

func ParseFile(source Source) ([]model.Bookmark, error) {
	data, err := os.ReadFile(source.Path)
	if err != nil {
		return nil, err
	}
	return Parse(data, source.Browser, source.IconPath)
}

func Parse(data []byte, browser, iconPath string) ([]model.Bookmark, error) {
	var file bookmarkFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	bookmarks := make([]model.Bookmark, 0)
	rootNames := make([]string, 0, len(file.Roots))
	for name := range file.Roots {
		rootNames = append(rootNames, name)
	}
	sort.Strings(rootNames)
	for _, name := range rootNames {
		collect(file.Roots[name], browser, iconPath, &bookmarks)
	}
	return bookmarks, nil
}

func collect(node bookmarkNode, browser, iconPath string, bookmarks *[]model.Bookmark) {
	if node.Type == "url" && node.URL != "" && node.Name != "" {
		*bookmarks = append(*bookmarks, model.Bookmark{Browser: browser, IconPath: iconPath, Name: node.Name, URL: node.URL})
	}
	for _, child := range node.Children {
		collect(child, browser, iconPath, bookmarks)
	}
}
