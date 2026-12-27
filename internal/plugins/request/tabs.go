package request

import (
	"net/url"
	"slices"
	"strings"

	"github.com/alanjm0532/godock/internal/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (p *Request) view() {
	ui.Effect(p.snapshotTabs)
	current := ui.NewMemo(func() *workspace {
		items, i := p.tabs.Get(), p.selected.Get()
		if i < 0 || i >= len(items) {
			return nil
		}
		return items[i]
	})
	ui.Column().Style(windowStyle).Children(func() {
		p.tabBar()
		ui.Dynamic(func() {
			if w := current.Get(); w != nil {
				w.view()
			}
		})
	})
}

func (p *Request) tabBar() {
	ui.Row().Style(requestTabBarStyle).Children(func() {
		bar := ui.TabsBase(p.selected)
		bar.List.Style(style.DocumentTabList).Scrollbars(false).Children(func() {
			ui.For(p.tabs, func(w *workspace) *workspace { return w }, func(w *workspace) {
				name := ui.NewMemo(func() string { return tabName(w.address.Get()) })
				bar.Tab().Label(name).Style(style.DocumentTab).Children(func() {
					ui.Text(name).Style(requestTabNameStyle)
					bar.CloseButton().Style(style.DocumentCloseTab).Children(func() {
						ui.Text("×").Style(style.DocumentCloseTabText)
					})
				})
				ui.OnCleanup(w.body.Buffer.OnEdit(func(_, _ editor.Snapshot, _ []editor.Change) {
					p.snapshotTabs()
				}))
			})
		})
		bar.OnClose(p.closeTab)
		bar.Reorder(func(from, to int) { p.tabs.Set(ui.MoveItems(p.tabs.Peek(), []int{from}, to)) })
		ui.Button("").Style(style.DocumentNewTabButton).Label(message("newTab")).Tooltip(message("newTab")).Children(func() {
			ui.Text("+").Style(style.DocumentNewTabText)
		}).OnClick(p.newTab)
	})
}

func tabName(address string) string {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "//" + address
	}
	if u, err := url.Parse(address); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return message("newTab")
}

func (p *Request) newTab() { p.addTab(draft{method: "GET"}) }

func (p *Request) addTab(d draft) {
	items := append(slices.Clone(p.tabs.Peek()), newWorkspace(d))
	p.tabs.Set(items)
	p.selected.Set(len(items) - 1)
}

func (p *Request) closeTab(index int) {
	items := slices.Clone(p.tabs.Peek())
	items[index].cancelRequest()
	p.tabs.Set(slices.Delete(items, index, index+1))
	if len(items) == 1 {
		p.newTab()
	}
}
