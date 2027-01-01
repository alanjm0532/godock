package entity

// WindowOpener lets a entity expose its standalone window from the settings page.
type WindowOpener interface {
	OpenWindow()
}
