package text

import s "github.com/egoist/mygo/style"

const (
	windowWidth  = 1100
	windowHeight = 760
)

var (
	pageStyle        = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	saveButtonStyle  = s.Of(s.Width(28), s.Height(28), s.Padding(0), s.NoShrink(true), s.Radius(4), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	saveIconStyle    = s.Of(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	editorBoxStyle   = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(14), s.Background(s.Palette.Background))
	editorStyle      = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Background(s.LightDark(s.Palette.Background, s.Palette.Surface)))
	emptyEditorStyle = s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted))
)
