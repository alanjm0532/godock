package safari

import (
	"os"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
	"github.com/alanjm0532/godock/internal/util"
	"howett.net/plist"
)

func ParseFile(path string) ([]model.Bookmark, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- path comes from platform discovery.
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

func Parse(data []byte) ([]model.Bookmark, error) {
	var value any
	if _, err := plist.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	bookmarks := make([]model.Bookmark, 0)
	collect(value, &bookmarks)
	return bookmarks, nil
}

func collect(value any, bookmarks *[]model.Bookmark) {
	dict, ok := value.(map[string]any)
	if ok {
		title, _ := dict["Title"].(string)
		if title == "" {
			uriDictionary, _ := dict["URIDictionary"].(map[string]any)
			title, _ = uriDictionary["title"].(string)
		}
		url, _ := dict["URLString"].(string)
		if title != "" && url != "" {
			*bookmarks = append(*bookmarks, model.Bookmark{Browser: util.BrowserSafari, Name: title, URL: url})
		}
		children, _ := dict["Children"].([]any)
		for _, child := range children {
			collect(child, bookmarks)
		}
		return
	}
	array, ok := value.([]any)
	if !ok {
		return
	}
	for _, child := range array {
		collect(child, bookmarks)
	}
}
