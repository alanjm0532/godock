package text

import s "github.com/egoist/mygo/style"

const (
	windowWidth  = 1100
	windowHeight = 760
)

var (
	pageStyle         = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	tabBarStyle       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(8, 10), s.Background(s.LightDark(s.Palette.Background, s.Palette.Surface)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	tabListStyle      = s.Of(s.Grow(1), s.MinWidth(0), s.Overflow(s.ScrollX))
	tabStyle          = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(2, 6), s.Radius(6), s.NoShrink(true), s.TextColor(s.Palette.TextMuted), s.BorderWidth(0, 0, 2, 0), s.BorderColor(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Accent)))
	tabNameStyle      = s.Of(s.MaxWidth(180))
	closeTabStyle     = s.Of(s.Width(18), s.Height(18), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	closeTabTextStyle = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(14))
	newTabButtonStyle = s.Of(s.Width(28), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	newTabTextStyle   = s.Of(s.FontSize(18), s.TextColor(s.Palette.TextMuted))
	saveButtonStyle   = s.Of(s.Width(28), s.Height(28), s.Padding(0), s.NoShrink(true), s.Radius(4), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	saveIconStyle     = s.Of(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	editorBoxStyle    = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(14), s.Background(s.Palette.Background))
	editorStyle       = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Background(s.LightDark(s.Palette.Background, s.Palette.Surface)))
	emptyEditorStyle  = s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted))
)
