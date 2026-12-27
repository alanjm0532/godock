package request

import (
	"github.com/alanjm0532/godock/internal/style"
	s "github.com/egoist/mygo/style"
)

const (
	windowWidth     = 1160
	windowHeight    = 720
	minWindowWidth  = 850
	minWindowHeight = 420
)

var (
	background          = s.Background(s.Palette.Background)
	tabStyle            = s.Of(s.Padding(8, 8), s.FontSize(13))
	metricStyle         = s.Of(hintStyle, s.SingleLine(true), s.NoShrink(true))
	windowStyle         = s.Of(s.Width(s.Fill), s.Height(s.Fill), background)
	requestTabBarStyle  = s.Of(style.DocumentTabBar, background)
	requestTabNameStyle = s.Of(style.DocumentTabName, s.SingleLine(true), s.FontSize(13))
	pageStyle           = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(16), s.Gap(14), background)
	barStyle            = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	methodStyle         = s.Of(background, s.MinWidth(114), s.Height(38), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold))
	addressStyle        = s.Of(background, s.Grow(1), s.MinWidth(0), s.Height(38), s.FontSize(14))
	sendStyle           = s.Of(s.Width(100), s.Height(38), s.FontWeight(s.Semibold), s.Radius(7), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(0), s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
	splitStyle          = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Gap(16))
	paneStyle           = s.Of(s.Grow(1), s.Width(0), s.MinWidth(0), s.Gap(10))
	frameStyle          = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8), s.Overflow(s.Clip))
	editorStyle         = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	toolbarStyle        = s.Of(barStyle, s.Padding(6, 8), background)
	toolStyle           = s.Of(s.FontSize(12), s.Padding(4, 9), s.Radius(5), background, s.Hover(s.Background(s.Palette.SurfaceHover)))
	hintStyle           = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	emptyStyle          = s.Of(s.Grow(1), s.Width(s.Fill), s.Padding(24), s.Align(s.Center), s.Justify(s.Center), s.Gap(10))
	errorStyle          = s.Of(s.TextColor(s.Palette.Danger), s.FontSize(13))
	statusStyle         = s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Success), s.Background(s.Palette.Success.Alpha(0.12)), s.Radius(6), s.Padding(3, 7))
	badStatusStyle      = s.Of(s.TextColor(s.Palette.Danger), s.Background(s.Palette.Danger.Alpha(0.12)))
	tableStyle          = s.Of(s.Width(s.Fill), s.MinHeight(0), s.Grow(1), s.Overflow(s.Scroll))
	rowStyle            = s.Of(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true), s.Padding(3, 5), s.Gap(6))
	cellStyle           = s.Of(s.Grow(1), s.Width(0), s.MinWidth(0), s.Height(32), s.FontSize(13), s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Hover(s.Background(s.Palette.Surface)), s.Focused(s.BorderColor(s.Palette.Accent)))
	removeStyle         = s.Of(s.Width(26), s.Height(26), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Danger), s.Background(s.Palette.SurfaceHover)))
)
