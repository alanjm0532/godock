// Package iconselect provides a MyGo select that displays an icon for each choice.
package iconselect

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Option pairs a selectable value with the icon shown in the popup.
type Option struct {
	Value    string
	Icon     ui.ImageSource
	Detail   string
	Disabled func() bool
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
		panel.Style(popupStyle, s.Width(sel.Trigger.LayoutBounds().W))
		for _, option := range options() {
			label := func() string { return name(option.Value) }
			sel.Item(option.Value).Label(label).Style(optionStyle).Children(func() {
				ui.Image(func() ui.ImageSource { return option.Icon }).Style(imageStyle)
				ui.Box().Style(clippedTextStyle).Children(func() {
					ui.Text(label).Style(noWrapStyle)
				})
			})
		}
	})
	return sel.Trigger
}

// Multiple returns a select that keeps its popup open while toggling options.
func Multiple(
	selected *ui.Signal[[]string],
	options func() []Option,
	name func(string) string,
	summary func() string,
) ui.Element {
	sel := ui.SelectBaseMultiple(selected)
	sel.Trigger.Style(triggerStyle).Value(summary).Children(func() {
		ui.Box().Style(clippedTextStyle).Children(func() {
			ui.Text(summary).Style(noWrapStyle)
		})
		selectArrow()
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(popupStyle, multiPopupStyle, s.Width(sel.Trigger.LayoutBounds().W))
		for _, option := range options() {
			label := func() string { return name(option.Value) }
			item := sel.Item(option.Value).Label(label).Style(optionStyle)
			if option.Disabled != nil {
				item.Disabled(option.Disabled)
			}
			item.Children(func() {
				ui.Text(func() string {
					if slices.Contains(selected.Get(), option.Value) {
						return "✓"
					}
					return ""
				}).Style(checkStyle)
				ui.Image(func() ui.ImageSource { return option.Icon }).Style(imageStyle)
				ui.Column().Style(clippedTextStyle).Children(func() {
					ui.Text(label).Style(noWrapStyle)
					if option.Detail != "" {
						ui.Text(option.Detail).Style(noWrapStyle, optionDetailStyle)
					}
				})
			})
		}
	})
	return sel.Trigger
}
