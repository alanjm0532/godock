package multiurl

import s "github.com/egoist/mygo/style"

var (
	inputListStyle  = s.Of(s.Gap(6))
	inputRowStyle   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))
	inputStyle      = s.Of(s.Grow(1), s.MinWidth(0))
	actionStyle     = s.Of(s.Width(28), s.Height(28), s.NoShrink(true), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(s.Palette.Danger), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Danger)))
	addStyle        = s.Of(s.Width(28), s.Height(28), s.NoShrink(true), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(s.Palette.Accent), s.Hover(s.TextColor(s.Palette.Accent)))
	actionIconStyle = s.Of(s.Width(14), s.Height(14))
)
