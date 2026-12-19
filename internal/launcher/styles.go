package launcher

import s "github.com/egoist/mygo/style"

var (
	page    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	search  = s.Of(s.Direction(s.Horizontal), s.Padding(16, 18), s.Gap(12), s.Align(s.Center))
	glass   = s.Of(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
	input   = s.Of(s.Grow(1), s.FontSize(22), s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Focused(s.BorderColor(s.Transparent)))
	results = s.Of(s.Grow(1), s.Height(0))
	list    = s.Of(s.Grow(1), s.Padding(6), s.Background(s.Transparent))
	empty   = s.Of(s.Position(s.Absolute), s.Top(6), s.Left(6), s.Padding(16), s.TextColor(s.Palette.TextMuted))
	footer  = s.Of(s.Direction(s.Horizontal), s.Padding(8, 16), s.Gap(16))
	hint    = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	row     = s.Of(s.Direction(s.Horizontal), s.Padding(6, 10), s.Gap(12), s.Align(s.Center), s.Radius(8), s.Width(s.Fill))
	// The chosen row shows the accent whether the list or the search field
	// has the focus: the field takes the keys.
	rowChosen = s.Of(row, s.Background(s.Palette.Accent.Alpha(0.85)), s.TextColor(s.Palette.AccentText))
	icon      = s.Of(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true))
	names     = s.Of(s.Grow(1), s.Gap(1))
	name      = s.SingleLine(true)
	place     = s.Of(s.FontSize(11), s.SingleLine(true), s.Opacity(0.75))
	rowStyle  = s.Of(s.Padding(0), s.Background(s.Transparent))
)
