package plugin

// WindowOpener lets a plugin expose its standalone window from the settings page.
type WindowOpener interface {
	OpenWindow()
}
