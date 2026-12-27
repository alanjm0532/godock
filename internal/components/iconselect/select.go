// Package iconselect provides a MyGo select that displays an icon for each choice.
package iconselect

import "github.com/egoist/mygo/ui"

// Option pairs a selectable value with the icon shown in the popup.
type Option struct {
	Value string
	Icon  ui.ImageSource
}

// New returns the select's trigger. Options are read each time the popup opens.
func New(
	selected *ui.Signal[string],
	options func() []Option,
	name func(string) string,
	selectedIcon func(string) ui.ImageSource,
) ui.Element {
	sel := ui.SelectBase(selected)
	sel.Trigger.Style(triggerStyle).Children(func() {
		ui.Image(func() ui.ImageSource {
			return selectedIcon(selected.Get())
		}).Style(imageStyle)
		ui.Text(func() string { return name(selected.Get()) }).Style(labelStyle)
		selectArrow()
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(popupStyle)
		for _, option := range options() {
			label := func() string { return name(option.Value) }
			sel.Item(option.Value).Label(label).Style(optionStyle).Children(func() {
				ui.Image(func() ui.ImageSource { return option.Icon }).Style(imageStyle)
				ui.Text(label)
			})
		}
	})
	return sel.Trigger
}
