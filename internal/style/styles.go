package style

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	PanelWidth           = 680
	PanelHeight          = 420
	PanelCornerRadius    = 16
	SettingsWindowWidth  = 800
	SettingsWindowHeight = 550
	IconSize             = 28
)

const darkBackground = "#202023"

// WindowBackground matches the UI palette while window content is loading.
const WindowBackground = "light-dark(#ffffff, " + darkBackground + ")"

// View applies GoDock's palette and follows the desktop's accessibility preferences.
func View(view func()) *ui.Content {
	return ui.View(func() {
		c := ui.Current()
		light := ui.LightTheme()
		dark := ui.DarkTheme()
		dark.Background = s.Hex(darkBackground)
		ui.Effect(func() {
			prefs := c.Preferences()
			c.SetThemes(light.WithPreferences(prefs), dark.WithPreferences(prefs))
		})
		view()
	})
}

// Search page styles.
var (
	searchPanelDarkMaterial = s.Background(s.Palette.Background.Alpha(0.8))
	searchPanelLightBorder  = s.Of(s.Radius(PanelCornerRadius), s.BorderWidth(1), s.BorderColor(s.Hex("#e9e9ed")))

	Page          = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	Search        = s.Of(s.Direction(s.Horizontal), s.Padding(16, 18), s.Gap(12), s.Align(s.Center))
	Glass         = s.Of(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
	Input         = s.Of(s.Grow(1), s.FontSize(22), s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Focused(s.BorderColor(s.Transparent)))
	ResultsBox    = s.Of(s.Grow(1), s.Height(0))
	List          = s.Of(s.Grow(1), s.Padding(6), s.Background(s.Transparent))
	Empty         = s.Of(s.Position(s.Absolute), s.Top(6), s.Left(6), s.Padding(16), s.TextColor(s.Palette.TextMuted))
	Footer        = s.Of(s.Direction(s.Horizontal), s.Padding(8, 16), s.Gap(16))
	FooterActions = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4))
	Hint          = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	HintExpanded  = s.Of(Hint, s.Grow(1))
	FooterButton  = s.Of(s.Width(24), s.Height(24), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	FooterIcon    = s.Of(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
	Row           = s.Of(s.Direction(s.Horizontal), s.Padding(6, 10), s.Gap(12), s.Align(s.Center), s.Radius(8), s.Width(s.Fill))
	// The chosen row shows the accent whether the list or the search field
	// has the focus: the field takes the keys.
	RowChosen     = s.Of(Row, s.Background(s.Palette.Accent.Alpha(0.85)), s.TextColor(s.Palette.AccentText))
	Icon          = s.Of(s.Width(IconSize), s.Height(IconSize), s.NoShrink(true))
	Names         = s.Of(s.Grow(1), s.Gap(1))
	Name          = s.SingleLine(true)
	Place         = s.Of(s.FontSize(11), s.SingleLine(true), s.Opacity(0.75))
	RowStyle      = s.Of(s.Padding(0), s.Background(s.Transparent))
	ResultDetails = s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(6), s.Radius(8), s.Background(s.Palette.Surface))
)

// Settings page styles.
var (
	settingsControlBackground = s.Background(s.LightDark(s.Transparent, s.Palette.Surface))

	SettingsButton            = settingsControlBackground
	SettingsPage              = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background))
	SettingsSidebar           = s.Of(s.Width(180), s.NoShrink(true), s.Padding(12, 0), s.Gap(8))
	SettingsSidebarBrand      = s.Of(s.Width(s.Fill), s.FontSize(14), s.FontWeight(s.Bold), s.Padding(8, 16))
	SettingsSidebarList       = s.Of(s.Grow(1), s.Background(s.Transparent))
	SettingsContent           = s.Of(s.Grow(1), s.MinWidth(0), s.Padding(28, 32), s.Gap(20), s.Overflow(s.Scroll))
	SettingsTitleRow          = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Center))
	SettingsGitHubButton      = s.Of(s.Width(28), s.Height(28), s.MarginLeft(s.AutoMargin), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	SettingsGitHubIcon        = s.Of(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	SettingsIconButton        = s.Of(s.Width(18), s.Height(22), s.NoShrink(true), s.Padding(0), s.BorderWidth(0), s.Radius(5), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.65))))
	SettingsActionIcon        = s.Of(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
	SettingsOpenWindowIcon    = s.Of(SettingsActionIcon, s.Width(16), s.Height(16), s.Translate(0, 1))
	SettingsTitle             = s.Of(s.FontSize(24), s.FontWeight(s.Bold))
	SettingsGroup             = s.Of(s.Gap(8))
	SettingsPluginHeaderRow   = s.Of(s.Align(s.Center), s.Width(s.Fill), s.MinHeight(44), s.Gap(12), s.Padding(6, 10))
	SettingsItemRow           = s.Of(SettingsPluginHeaderRow, s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.7))))
	SettingsPluginLabelRow    = s.Of(s.Grow(1), s.MinWidth(0), s.Gap(5))
	SettingsPluginLabel       = s.Of(SettingsLabel, s.SingleLine(true))
	SettingsPluginSwitch      = s.Of(s.NoShrink(true))
	SettingsPluginOptions     = s.Of(s.Gap(10), s.Padding(4, 14, 14))
	SettingsEngineRow         = s.Of(s.Gap(6), s.Padding(8, 0))
	SettingsEngineName        = s.Of(settingsControlBackground, s.Grow(1), s.MinWidth(120))
	SettingsEngineTemplate    = s.Of(settingsControlBackground, s.Width(s.Fill))
	SettingsRow               = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(4, 0))
	SettingsRowText           = s.Of(s.Grow(1), s.Gap(3))
	SettingsActionButton      = s.Of(SettingsButton, s.FontSize(12))
	SettingsPermissionTitle   = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	SettingsPermissionActions = s.Of(s.Width(s.Fill), s.Justify(s.End), s.Gap(8))
	SettingsLabel             = s.Of(s.FontSize(14))
	SettingsDescription       = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	SettingsSelect            = s.Of(SettingsButton, s.Width(190))

	SettingsKeywordLayout       = s.Of(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(14))
	SettingsKeywordPicker       = s.Of(s.Width(150), s.MinWidth(95), s.NoShrink(false), s.Padding(0), s.Background(s.Transparent))
	SettingsKeywordDetail       = s.Of(s.Grow(1), s.MinWidth(0), s.Gap(16))
	SettingsKeywordTitle        = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	SettingsKeywordField        = s.Of(s.Width(s.Fill), s.Gap(6))
	SettingsKeywordTags         = s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(5))
	SettingsKeywordTag          = s.Of(s.MaxWidth(220), s.Padding(3, 7), s.Gap(4), s.Radius(5), s.Background(s.Palette.SurfaceHover))
	SettingsCustomKeywordTag    = s.Of(SettingsKeywordTag, s.Background(s.Palette.Accent.Alpha(0.14)))
	SettingsKeywordTagText      = s.Of(s.MinWidth(0), s.SingleLine(true))
	SettingsRemoveKeywordButton = s.Of(SettingsIconButton, s.Width(16), s.Height(16))
	SettingsKeywordInput        = s.Of(s.Grow(1), s.MinWidth(0))
	SettingsKeywordActions      = s.Of(s.Width(s.Fill), s.Gap(8))
)

// SettingsShortcutScope controls the Surface color of the recorder's internal field.
func SettingsShortcutScope() ui.Element {
	c := ui.Current()
	return ui.Themed(func() *ui.Theme {
		theme := c.Theme()
		if theme.Dark {
			return nil
		}
		light := *theme
		light.Surface = s.Transparent
		return &light
	}).Style(s.Background(s.Transparent))
}

// SearchPanelStyle adapts the panel to the current theme and native material.
func SearchPanelStyle(c *ui.Context) s.Attr {
	vibrant := c.Vibrancy()
	return s.Dynamic(func() s.Attr {
		dark := c.Theme().Dark
		if vibrant.Get() {
			if dark {
				return searchPanelDarkMaterial
			}
			return s.Background(s.Transparent)
		}
		if !dark {
			return searchPanelLightBorder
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

// Document tabs shared by entity windows.
var (
	DocumentTabBar       = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(8, 10), s.Background(s.LightDark(s.Palette.Background, s.Palette.Surface)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	DocumentTabList      = s.Of(s.Grow(1), s.MinWidth(0), s.Overflow(s.ScrollX))
	DocumentTab          = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(2, 6), s.Radius(6), s.NoShrink(true), s.TextColor(s.Palette.TextMuted), s.BorderWidth(0, 0, 2, 0), s.BorderColor(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Accent)))
	DocumentTabName      = s.Of(s.MinWidth(0), s.NoWrap(true), s.Overflow(s.Clip))
	DocumentCloseTab     = s.Of(s.Width(18), s.Height(18), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	DocumentCloseTabText = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(14))
	DocumentNewTabButton = s.Of(s.Width(28), s.Height(28), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	DocumentNewTabText   = s.Of(s.FontSize(18), s.TextColor(s.Palette.TextMuted))
)
