package model

import "github.com/alanjm0532/godock/internal/util"

// Bookmark is a browser bookmark ready for display and opening.
type Bookmark struct {
	Browser util.Browser
	Name    string
	URL     string
}
