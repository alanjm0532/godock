package web

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pluginRowStyle    = s.Of(s.Padding(4, 0))
	pluginSettingsRow = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.Padding(2, 0))
	pluginIconStyle   = s.Of(s.Width(24), s.Height(24), s.NoShrink(true))
	pluginNameStyle   = s.Of(s.Width(s.Auto), s.NoShrink(true), s.MarginLeft(6))
	pluginActionGroup = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(1), s.MarginLeft(s.AutoMargin), s.MarginRight(3), s.NoShrink(true))
	pluginSwitchStyle = s.Of(s.NoShrink(true))
	editPluginIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>`))
	openPluginIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg>`))
	removePluginIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M10 11v6M14 11v6"/></svg>`))
)
