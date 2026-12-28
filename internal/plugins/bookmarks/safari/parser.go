package safari

import (
	"os"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
	"howett.net/plist"
)

func ParseFile(source Source) ([]model.Bookmark, error) {
	data, err := os.ReadFile(source.Path)
	if err != nil {
		return nil, err
	}
	return Parse(data, source.IconPath)
}

func Parse(data []byte, iconPath string) ([]model.Bookmark, error) {
	var value any
	if _, err := plist.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	bookmarks := make([]model.Bookmark, 0)
	collect(value, iconPath, &bookmarks)
	return bookmarks, nil
}

func collect(value any, iconPath string, bookmarks *[]model.Bookmark) {
	dict, ok := value.(map[string]any)
	if ok {
		title, _ := dict["Title"].(string)
		url, _ := dict["URLString"].(string)
		if title != "" && url != "" {
			*bookmarks = append(*bookmarks, model.Bookmark{Browser: "Safari", IconPath: iconPath, Name: title, URL: url})
		}
		children, _ := dict["Children"].([]any)
		for _, child := range children {
			collect(child, iconPath, bookmarks)
		}
		return
	}
	array, ok := value.([]any)
	if !ok {
		return
	}
	for _, child := range array {
		collect(child, iconPath, bookmarks)
	}
}
