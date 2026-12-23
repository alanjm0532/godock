package request

import s "github.com/egoist/mygo/style"

var (
	pageStyle         = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(18), s.Gap(12), s.Background(s.Hex("#ffffff")))
	requestRowStyle   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill))
	methodStyle       = s.Of(s.Width(112), s.MinWidth(112))
	urlStyle          = s.Of(s.Grow(1), s.MinWidth(240))
	labelStyle        = s.Of(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Hex("#57606a")))
	sectionStyle      = s.Of(s.Direction(s.Vertical), s.Gap(6), s.Width(s.Fill), s.MinHeight(0))
	headerStyle       = s.Of(s.Direction(s.Vertical), s.Gap(4), s.Width(s.Fill), s.Height(110), s.MinHeight(0))
	bodyStyle         = s.Of(s.Direction(s.Vertical), s.Gap(4), s.Width(s.Fill), s.Height(180), s.MinHeight(0))
	responseStyle     = s.Of(s.Direction(s.Vertical), s.Gap(4), s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	responseTextStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinHeight(0), s.NoWrap(true), s.Background(s.Hex("#f6f8fa")))
	statusStyle       = s.Of(s.FontSize(12), s.TextColor(s.Hex("#57606a")))
)
