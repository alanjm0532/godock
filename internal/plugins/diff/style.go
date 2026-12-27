package diff

import s "github.com/egoist/mygo/style"

const (
	diffWindowWidth  = 1200
	diffWindowHeight = 700
)

var (
	diffPageStyle   = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(s.Palette.Background))
	diffLabelsStyle = s.Of(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Stretch))
	diffLabelStyle  = s.Of(s.Grow(1), s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	diffViewerStyle = s.Of(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
	diffStatusStyle = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Align(s.Center))
)
