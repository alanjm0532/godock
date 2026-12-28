package searchkeywords

import (
	"strings"

	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo/ui"
)

func Editor(name string, load func() []string, save func([]string) error) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	label := locales.Catalog.Say("pluginSearchKeywords", nil)
	ui.Button("").Style(appstyle.SettingsKeywordButton).Label(label).Tooltip(label).Children(func() {
		ui.Icon(appstyle.SettingsIcon).Style(appstyle.SettingsGearIcon)
	}).OnClick(func() {
		var text strings.Builder
		for i, word := range load() {
			if i > 0 {
				text.WriteByte('\n')
			}
			text.WriteString(word)
		}
		draft.Set(text.String())
		open.Set(true)
	})
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label(label).Style(appstyle.SettingsKeywordDialog)
		ui.Text(name).Style(appstyle.SettingsKeywordTitle)
		ui.Text(locales.Catalog.Say("pluginSearchKeywordsHint", nil)).Style(appstyle.SettingsDescription)
		submit := func() {
			words := util.NormalizeSearchKeywords(strings.Split(draft.Peek(), "\n"))
			if err := save(words); err != nil {
				ui.Current().Toast(locales.Catalog.Say("pluginSearchKeywordsSaveFailed", nil))
				return
			}
			open.Set(false)
		}
		ui.TextArea(draft).OnSubmit(submit).Label(label).Style(appstyle.SettingsKeywordInput).AutoFocus()
		ui.Row().Style(appstyle.SettingsKeywordActions).Children(func() {
			ui.Button(locales.Catalog.Say("cancelPluginSearchKeywords", nil)).OnClick(func() { open.Set(false) })
			ui.PrimaryButton(locales.Catalog.Say("savePluginSearchKeywords", nil)).OnClick(submit)
		})
	})
}
