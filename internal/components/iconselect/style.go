package iconselect

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	selectWidth  = 150
	selectHeight = 30
)

var (
	selectFontSize = s.FontSize(12)
	triggerStyle   = s.Of(
		s.Background(s.LightDark(s.Transparent, s.Palette.Surface)),
		s.Width(selectWidth), s.Height(selectHeight), selectFontSize,
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Gap(6), s.Padding(4, 10), s.Radius(6), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	imageStyle = s.Of(s.Width(20), s.Height(20), s.NoShrink(true))
	labelStyle = s.Of(s.Grow(1), s.SingleLine(true))
	popupStyle = s.Of(
		s.Gap(2), s.Padding(4), s.Radius(8), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	optionStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(6, 8),
		s.Radius(5), selectFontSize, s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	arrowStyle        = s.Of(s.Width(10), s.Height(10), s.NoShrink(true), s.AlignSelf(s.Center))
	clippedTextStyle  = s.Of(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip))
	noWrapStyle       = s.NoWrap(true)
	checkStyle        = s.Of(s.Width(12), s.NoShrink(true))
	multiPopupStyle   = s.Of(s.MaxHeight(300), s.Overflow(s.Scroll))
	optionDetailStyle = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
)

func selectArrow() {
	ui.Box().Style(arrowStyle).Draw(func(p *ui.Painter, bounds ui.Rect) {
		var path ui.Path
		path.MoveTo(bounds.X+bounds.W*0.1, bounds.Y+bounds.H*0.3)
		path.LineTo(bounds.X+bounds.W*0.5, bounds.Y+bounds.H*0.7)
		path.LineTo(bounds.X+bounds.W*0.9, bounds.Y+bounds.H*0.3)
		p.StrokePath(&path, 1.5, s.Palette.TextMuted)
	})
}
