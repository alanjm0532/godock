package diff

import s "github.com/egoist/mygo/style"

const (
	diffWindowWidth  = 1200
	diffWindowHeight = 700
)

var (
	diffPageStyle    = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(s.Hex("#ffffff")))
	diffEditorsStyle = s.Of(s.Direction(s.Horizontal), s.Grow(1), s.MinHeight(0), s.Gap(12), s.Align(s.Stretch))
	diffPaneStyle    = s.Of(s.Direction(s.Vertical), s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(6))
	diffLabelStyle   = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Hex("#24292f")))
	diffEditorStyle  = s.Of(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.BorderWidth(1), s.BorderColor(s.Hex("#d0d7de")), s.Radius(8))
	diffStatusStyle  = s.Of(s.FontSize(13), s.TextColor(s.Hex("#57606a")), s.Align(s.Center))
)
