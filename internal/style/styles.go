package style

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	PanelWidth  = 680
	PanelHeight = 420
	IconSize    = 28
)

var (
	Page         = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	Search       = s.Of(s.Direction(s.Horizontal), s.Padding(16, 18), s.Gap(12), s.Align(s.Center))
	Glass        = s.Of(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
	Input        = s.Of(s.Grow(1), s.FontSize(22), s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Focused(s.BorderColor(s.Transparent)))
	ResultsBox   = s.Of(s.Grow(1), s.Height(0))
	List         = s.Of(s.Grow(1), s.Padding(6), s.Background(s.Transparent))
	Empty        = s.Of(s.Position(s.Absolute), s.Top(6), s.Left(6), s.Padding(16), s.TextColor(s.Palette.TextMuted))
	Footer       = s.Of(s.Direction(s.Horizontal), s.Padding(8, 16), s.Gap(16))
	Hint         = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	HintExpanded = s.Of(Hint, s.Grow(1))
	Row          = s.Of(s.Direction(s.Horizontal), s.Padding(6, 10), s.Gap(12), s.Align(s.Center), s.Radius(8), s.Width(s.Fill))
	// The chosen row shows the accent whether the list or the search field
	// has the focus: the field takes the keys.
	RowChosen = s.Of(Row, s.Background(s.Palette.Accent.Alpha(0.85)), s.TextColor(s.Palette.AccentText))
	Icon      = s.Of(s.Width(IconSize), s.Height(IconSize), s.NoShrink(true))
	Names     = s.Of(s.Grow(1), s.Gap(1))
	Name      = s.SingleLine(true)
	Place     = s.Of(s.FontSize(11), s.SingleLine(true), s.Opacity(0.75))
	RowStyle  = s.Of(s.Padding(0), s.Background(s.Transparent))
)

// RootBackground leaves the root transparent while native vibrancy is active.
func RootBackground(vibrant ui.Reader[bool]) s.Attr {
	return s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	})
}

// SelectedRow applies the selected-row appearance without putting selection
// logic in the view package.
func SelectedRow(selected func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		if selected() {
			return RowChosen
		}
		return Row
	})
}
