//go:build !darwin

package bookmarks

import "github.com/alanjm0532/godock/pkg/plugin"

func (*Bookmarks) renderBookmarkAccess(plugin.SettingsContext) {}
