package timeselect

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var downIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

func New(selected *ui.Signal[string], options []string, label string) ui.Element {
	button := ui.Button("").Style(triggerStyle).Label(label)
	button.Children(func() {
		ui.Text(selected).Style(s.SingleLine(true), s.Grow(1))
		ui.Icon(downIcon).Style(s.Width(14), s.Height(14))
	})
	return button.PopoverMenuButton(func(menu *ui.Menu) {
		menu.Style(menuStyle).ItemStyle(menuItemStyle)
		for _, option := range options {
			value := option
			menu.Item(value).OnClick(func() {
				selected.Set(value)
			}).Content(func(content ui.MenuItemContent) {
				ui.Row().Style(s.Dynamic(func() s.Attr {
					if selected.Get() == value {
						return optionSelectedStyle
					}
					return optionStyle
				})).Children(func() {
					ui.Text(value)
				})
			})
		}
	})
}
