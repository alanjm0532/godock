package jsonformatter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

var (
	jsonPageStyle          = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(10), s.Background(s.Palette.Background))
	jsonEditorBoxStyle     = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8))
	jsonEditorStyle        = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
	jsonToolbarStyle       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(2, 0))
	jsonToolbarSpacerStyle = s.Of(s.Grow(1))
	jsonButtonStyle        = s.Of(s.Padding(4, 8), s.Radius(4), s.FontSize(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

func jsonEditorTheme() *editor.Theme {
	property := s.LightDark(s.Hex("#c00000"), s.Hex("#ff7b72"))
	quoted := s.LightDark(s.Hex("#005cc5"), s.Hex("#a5d6ff"))
	number := s.LightDark(s.Hex("#009c62"), s.Hex("#7ee787"))
	punctuation := s.LightDark(s.Hex("#303030"), s.Palette.Text)
	theme := &editor.Theme{Brackets: [4]s.Color{punctuation, quoted, number, property}}
	theme.Tokens[editor.TokenProperty].Color = property
	theme.Tokens[editor.TokenString].Color = quoted
	theme.Tokens[editor.TokenEscape].Color = quoted
	theme.Tokens[editor.TokenNumber].Color = number
	theme.Tokens[editor.TokenConstant].Color = s.LightDark(s.Hex("#005cc5"), s.Hex("#d2a8ff"))
	theme.Tokens[editor.TokenOperator].Color = punctuation
	theme.Tokens[editor.TokenPunctuation].Color = punctuation
	theme.Tokens[editor.TokenComment].Color = s.LightDark(s.Hex("#9ca3af"), s.Palette.TextMuted)
	return theme
}
