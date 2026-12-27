package calculator

import s "github.com/egoist/mygo/style"

const (
	calculatorWindowWidth      = 640
	calculatorWindowBaseHeight = 96
	calculatorHistoryHeight    = 88
	calculatorWindowMinHeight  = calculatorWindowBaseHeight + calculatorHistoryHeight*3
	calculatorWindowMaxHeight  = 620
)

var (
	calculatorPageStyle = s.Of(
		s.Direction(s.Vertical),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(10),
		s.Background(s.Palette.Background),
	)
	calculatorClearButtonStyle = s.Of(
		s.Width(60),
		s.Height(38),
		s.Padding(0),
		s.FontSize(16),
		s.Radius(6),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	calculatorHistoryBoxStyle = s.Of(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(8),
	)
	calculatorHistoryStyle    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4))
	calculatorHistoryRowStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(12, 14),
		s.Radius(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border.Alpha(0.65)),
	)
	calculatorHistoryEntryRowStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(10), s.Width(s.Fill))
	calculatorLatestMarkerStyle    = s.Of(s.Width(3), s.Height(s.Fill), s.Radius(2), s.Background(s.Palette.Accent.Alpha(0.45)))
	calculatorEntryStyle           = s.Of(s.Direction(s.Vertical), s.Gap(6), s.Grow(1), s.Width(s.Fill))
	calculatorExpressionStyle      = s.Of(s.FontSize(20), s.TextColor(s.Palette.Text))
	calculatorResultStyle          = s.Of(s.Width(s.Fill), s.FontSize(24), s.TextColor(s.Palette.Text), s.TextAlign(s.End))
	calculatorInputRowStyle        = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 0))
	calculatorInputStyle           = s.Of(s.Grow(1), s.FontSize(18))
	calculatorSubmitButtonStyle    = s.Of(
		s.Width(68),
		s.Height(42),
		s.Padding(0),
		s.FontSize(20),
		s.Radius(6),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
)
