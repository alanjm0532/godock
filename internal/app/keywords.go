package app

import (
	"slices"
	"strings"

	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	pluginapi "github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo/ui"
)

type keywordTarget struct {
	pluginapi.KeywordSettingsEntry
	description string
	defaults    []string
	editable    bool
}

func (l *App) keywordSettings() {
	title := locales.Catalog.Say("searchKeywords", nil)
	ui.Text(title).Style(appstyle.SettingsTitle)
	plugins := l.settingsPlugins()
	targets := ui.NewMemoFunc(func() []keywordTarget {
		items := make([]keywordTarget, 0, len(plugins))
		var descriptions []keywordTarget
		for _, p := range plugins {
			manifest := p.Manifest()
			_, opensWindow := p.(pluginapi.WindowOpener)
			entry := pluginapi.KeywordSettingsEntry{
				ID:   manifest.ID,
				Name: manifest.Name,
			}
			var defaults []string
			if opensWindow {
				entry.LoadKeywords = func() []string {
					return l.settings.pluginKeywords[manifest.ID]
				}
				entry.SaveKeywords = func(words []string) error {
					return l.setPluginKeywords(manifest.ID, words)
				}
				defaults = util.NormalizeSearchKeywords(append(manifestKeywords(manifest), manifest.SearchPrefixes...))
			}
			item := keywordTarget{
				KeywordSettingsEntry: entry,
				description:          manifest.Description,
				defaults:             defaults,
				editable:             opensWindow,
			}
			if manifest.ID != "webplugins" {
				if opensWindow {
					items = append(items, item)
				} else {
					descriptions = append(descriptions, item)
				}
			}
			if provider, ok := p.(pluginapi.KeywordSettingsProvider); ok {
				for _, entry := range provider.KeywordSettingsEntries() {
					entry.ID = manifest.ID + "/" + entry.ID
					save := entry.SaveKeywords
					entry.SaveKeywords = func(words []string) error {
						if err := save(words); err != nil {
							return err
						}
						l.coordinator.Search(l.query.Peek())
						return nil
					}
					items = append(items, keywordTarget{
						KeywordSettingsEntry: entry,
						defaults:             util.NormalizeSearchKeywords([]string{entry.Name}),
						editable:             true,
					})
				}
			}
		}
		return append(items, descriptions...)
	}, func(a, b []keywordTarget) bool {
		// Keep the current editor mounted when a Web plugin publishes its new keywords.
		return slices.EqualFunc(a, b, func(x, y keywordTarget) bool {
			return x.ID == y.ID && x.Name == y.Name && x.description == y.description &&
				x.editable == y.editable && slices.Equal(x.defaults, y.defaults)
		})
	})

	selected := ui.NewSignal("")
	ui.WatchFunc(targets.Get, func(items, _ []keywordTarget) {
		id := selected.Peek()
		if len(items) > 0 && !slices.ContainsFunc(items, func(item keywordTarget) bool { return item.ID == id }) {
			selected.Set(items[0].ID)
		}
	}, nil)
	ui.Row().Style(appstyle.SettingsKeywordLayout).Children(func() {
		ui.Sidebar(selected, func() {
			ui.Dynamic(func() {
				for _, item := range targets.Get() {
					ui.SidebarItem(item.ID, nil, item.Name).TooltipTruncated()
				}
			})
		}).Label(locales.Plugins()).Style(appstyle.SettingsKeywordPicker)
		ui.Divider()
		ui.Column().Style(appstyle.SettingsKeywordDetail).Children(func() {
			ui.Dynamic(func() {
				id := selected.Get()
				items := targets.Get()
				if index := slices.IndexFunc(items, func(item keywordTarget) bool { return item.ID == id }); index >= 0 {
					item := items[index]
					ui.Text(item.Name).Style(appstyle.SettingsKeywordTitle)
					if item.editable {
						keywordEditor(item)
					} else {
						ui.Text(item.description).Style(appstyle.SettingsDescription)
					}
				}
			})
		})
	})
}

func keywordEditor(item keywordTarget) {
	custom := ui.NewSignalFunc(util.NormalizeSearchKeywords(item.LoadKeywords()), slices.Equal[[]string])
	draft := ui.NewSignal("")
	c := ui.Current()
	save := func(words []string) bool {
		if err := item.SaveKeywords(words); err != nil {
			c.Toast(locales.Catalog.Say("pluginSearchKeywordsSaveFailed", nil))
			return false
		}
		custom.Set(words)
		return true
	}
	add := func() {
		word := strings.TrimSpace(draft.Peek())
		words := custom.Peek()
		if word == "" {
			return
		}
		matches := func(existing string) bool { return strings.EqualFold(existing, word) }
		if slices.ContainsFunc(item.defaults, matches) || slices.ContainsFunc(words, matches) {
			c.Toast(locales.Catalog.Say("duplicateSearchKeyword", nil))
			return
		}
		if save(append(slices.Clone(words), word)) {
			draft.Set("")
		}
	}

	ui.Column().Style(appstyle.SettingsKeywordField).Children(func() {
		ui.Text(locales.Catalog.Say("defaultSearchKeywords", nil)).Style(appstyle.SettingsDescription)
		ui.Row().Style(appstyle.SettingsKeywordTags).Children(func() {
			for _, word := range item.defaults {
				ui.Row().Style(appstyle.SettingsKeywordTag).Children(func() {
					ui.Text(word).Style(appstyle.SettingsKeywordTagText).TooltipTruncated()
				})
			}
		})
	})
	ui.Column().Style(appstyle.SettingsKeywordField).Children(func() {
		ui.Text(locales.Catalog.Say("pluginSearchKeywords", nil)).Style(appstyle.SettingsDescription)
		ui.Row().Style(appstyle.SettingsKeywordTags).Children(func() {
			ui.Show(func() bool { return len(custom.Get()) == 0 }, func() {
				ui.Text(locales.Catalog.Say("noCustomSearchKeywords", nil)).Style(appstyle.SettingsDescription)
			})
			ui.For(custom, func(word string) string { return word }, func(word string) {
				ui.Row().Style(appstyle.SettingsCustomKeywordTag).Children(func() {
					ui.Text(word).Style(appstyle.SettingsKeywordTagText).TooltipTruncated()
					remove := locales.Catalog.Say("removeSearchKeyword", nil)
					ui.Button("×").Label(remove + " " + word).Tooltip(remove).
						Style(appstyle.SettingsRemoveKeywordButton).OnClick(func() {
						words := slices.DeleteFunc(slices.Clone(custom.Peek()), func(value string) bool {
							return value == word
						})
						save(words)
					})
				})
			})
		})
		ui.Row().Style(appstyle.SettingsKeywordActions).Children(func() {
			label := locales.Catalog.Say("searchKeywordInput", nil)
			input := ui.TextInput(draft)
			submit := func() {
				add()
				input.Focus()
			}
			input.Placeholder(label).OnSubmit(submit).Label(label).Style(appstyle.SettingsKeywordInput)
			ui.PrimaryButton(locales.Catalog.Say("addSearchKeyword", nil)).OnClick(submit)
		})
	})
}
