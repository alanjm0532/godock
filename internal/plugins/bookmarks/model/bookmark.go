package model

// Bookmark is a browser bookmark ready for display and opening.
type Bookmark struct {
	Browser  string
	IconPath string
	Name     string
	URL      string
}
