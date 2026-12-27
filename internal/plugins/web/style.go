package web

import (
	appstyle "github.com/alanjm0532/godock/internal/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pluginRowStyle     = s.Of(s.Padding(4, 0))
	pluginSettingsRow  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.Padding(2, 0))
	pluginIconStyle    = s.Of(s.Width(24), s.Height(24), s.NoShrink(true))
	pluginNameStyle    = s.Of(s.Width(s.Auto), s.NoShrink(true), s.MarginLeft(6))
	pluginActionGroup  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MarginLeft(s.AutoMargin), s.MarginRight(6), s.NoShrink(true))
	pluginSwitchStyle  = s.Of(s.NoShrink(true))
	pluginActionButton = s.Of(appstyle.SettingsButton, s.Width(32), s.Height(32), s.Padding(0))
	pluginActionIcon   = s.Of(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	openPluginIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg>`))
	removePluginIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M10 11v6M14 11v6"/></svg>`))
)
