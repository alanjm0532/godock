package text

import s "github.com/egoist/mygo/style"

const (
	windowWidth  = 1100
	windowHeight = 760
)

var editorStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14), s.BorderWidth(0), s.Background(s.Palette.Background))
