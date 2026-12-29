package todo

import s "github.com/egoist/mygo/style"

const (
	windowWidth     = 900
	windowHeight    = 640
	minWindowWidth  = 680
	minWindowHeight = 480
)

var (
	pageStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)
	contentStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Stretch),
	)
	sidebarStyle = s.Of(
		s.Width(280),
		s.NoShrink(true),
		s.Padding(24, 12, 20),
		s.Gap(12),
		s.Background(s.LightDark(s.Palette.Background, s.Palette.Surface)),
	)
	navStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(11),
		s.Padding(9, 13),
		s.Radius(8),
		s.BorderWidth(0),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	navSelectedStyle = s.Of(
		navStyle,
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
	)
	navCountStyle = s.Of(
		s.MarginLeft(s.AutoMargin),
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)
	navSelectedCountStyle = s.Of(
		navCountStyle,
		s.TextColor(s.Palette.AccentText),
	)
	mainStyle = s.Of(
		s.Grow(1),
		s.Width(0),
		s.MinWidth(0),
		s.Padding(24, 28),
		s.Gap(14),
		s.Overflow(s.Scroll),
	)
	headingStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Gap(13),
	)
	headingTitleStyle = s.Of(
		s.FontSize(24),
		s.FontWeight(s.Bold),
	)
	headingDetailStyle = s.Of(
		s.FontSize(13),
		s.Padding(4, 0, 0, 0),
		s.TextColor(s.Palette.TextMuted),
	)
	searchStyle = s.Of(
		s.Width(200),
		s.Height(36),
		s.MarginLeft(s.AutoMargin),
		s.AlignSelf(s.Center),
		s.Background(s.Palette.Background),
	)
	composeStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(7, 8, 7, 13),
		s.Radius(8),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	composeInputStyle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Background(s.Transparent),
		s.BorderColor(s.Transparent),
		s.Focused(s.BorderColor(s.Transparent)),
	)
	composeDateStyle = s.Of(
		s.Padding(6, 8),
		s.FontSize(13),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	composeClearStyle = s.Of(
		s.Width(24),
		s.Height(24),
		s.Padding(0),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	primaryButtonStyle = s.Of(
		s.Padding(7, 14),
		s.Radius(6),
		s.BorderWidth(0),
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
	)
	composeAddStyle = s.Of(
		primaryButtonStyle,
		s.Padding(7, 15),
		s.MarginLeft(4),
	)
	sectionTitleStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.Padding(8, 0, 3, 0),
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
	)
	sectionCountStyle = s.Of(
		s.MarginLeft(8),
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)
	listStyle = s.Of(
		s.Width(s.Fill),
		s.MinHeight(0),
	)
	taskRowStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(7, 3),
		s.MinHeight(52),
	)
	completionToggleStyle = s.Of(
		s.Width(20),
		s.Height(20),
		s.NoShrink(true),
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	completionBoxStyle = s.Of(
		s.Width(18),
		s.Height(18),
		s.Radius(4),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong),
		s.Background(s.Palette.Background),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	completionBoxDoneStyle = s.Of(
		completionBoxStyle,
		s.BorderWidth(2),
		s.BorderColor(s.Hex("#16a34a")),
	)
	completionCheckStyle = s.Of(
		s.Width(14),
		s.Height(14),
		s.TextColor(s.Hex("#16a34a")),
		s.Translate(0, 1),
	)
	taskTextStyle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(2),
	)
	taskSlotStyle = s.Of(
		s.Width(48),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Start),
	)
	taskTitleStyle = s.Of(
		s.SingleLine(true),
		s.FontSize(16),
	)
	taskDoneStyle = s.Of(
		taskTitleStyle,
		s.TextColor(s.Palette.TextMuted),
		s.Opacity(0.7),
	)
	taskMetaStyle = s.Of(
		s.FontSize(13),
		s.TextColor(s.Palette.TextMuted),
	)
	taskScheduleStyle = s.Of(
		s.Padding(5, 0),
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.BorderWidth(0),
		s.TextColor(s.Palette.Accent),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	taskDeleteStyle = s.Of(
		s.Width(24),
		s.Height(24),
		s.Padding(0),
		s.BorderWidth(0),
		s.TextColor(s.LightDark(s.Hex("#dc2626"), s.Hex("#f87171"))),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.LightDark(s.Hex("#fee2e2"), s.Hex("#450a0a")))),
	)
	emptyStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(24),
		s.Align(s.Center),
		s.TextColor(s.Palette.TextMuted),
	)
	pickerStyle = s.Of(
		s.Width(260),
		s.MaxWidth(520),
		s.Padding(14),
		s.Gap(6),
		s.Background(s.LightDark(s.Palette.Background, s.Palette.Surface)),
		s.Radius(10),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	pickerSummaryStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.MinHeight(32),
		s.Gap(8),
	)
	pickerSummaryLabelStyle = s.Of(
		s.FontSize(14),
		s.TextColor(s.Palette.Text),
	)
	pickerSummarySwitchStyle = s.Of(
		s.MarginLeft(s.AutoMargin),
	)
	pickerTimeRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.MinHeight(36),
		s.Gap(8),
	)
	pickerTimeLabelStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
	)
	pickerCalendarStyle = s.Of(
		s.Width(224),
		s.AlignSelf(s.Center),
	)
	pickerToolbarStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Width(s.Fill),
		s.Gap(8),
	)
	pickerTodayButtonStyle = s.Of(
		s.BorderWidth(0),
		s.Padding(6, 8),
		s.TextColor(s.Palette.Accent),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.MarginRight(s.AutoMargin),
	)
	pickerClockStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(2),
		s.MarginLeft(s.AutoMargin),
	)
)
