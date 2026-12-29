package timeselect

import s "github.com/egoist/mygo/style"

var (
	triggerStyle = s.Of(
		s.Width(52),
		s.MinWidth(0),
		s.Padding(3, 6),
		s.FontSize(14),
		s.Background(s.LightDark(s.Transparent, s.Palette.Surface)),
	)
	menuStyle = s.Of(
		s.Padding(4),
		s.MinWidth(60),
	)
	menuItemStyle = s.Of(
		s.Padding(0),
	)
	optionStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(4, 8),
		s.Radius(5),
	)
	optionSelectedStyle = s.Of(
		optionStyle,
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
	)
)
