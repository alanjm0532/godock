package web

import s "github.com/egoist/mygo/style"

var (
	pluginRowStyle        = s.Of(s.Gap(6), s.Padding(8, 0))
	pluginFieldLabelStyle = s.Of(s.Width(64), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	pluginKeywordsStyle   = s.Of(s.Grow(1))
)
