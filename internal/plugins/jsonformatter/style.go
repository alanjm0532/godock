package jsonformatter

import s "github.com/egoist/mygo/style"

var (
	jsonPageStyle          = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(10), s.Background(s.Hex("#ffffff")))
	jsonEditorBoxStyle     = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.BorderWidth(1), s.BorderColor(s.Hex("#d0d7de")), s.Radius(8))
	jsonEditorStyle        = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
	jsonToolbarStyle       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(2, 0))
	jsonToolbarSpacerStyle = s.Of(s.Grow(1))
	jsonButtonStyle        = s.Of(s.Padding(4, 8), s.Radius(4), s.FontSize(12), s.BorderWidth(1), s.BorderColor(s.Hex("#d0d7de")), s.Background(s.Hex("#f6f8fa")), s.Hover(s.Background(s.Hex("#eaeef2"))))
)
