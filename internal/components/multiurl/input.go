// Package multiurl provides a dynamic list of URL inputs.
package multiurl

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

type row struct {
	id    int
	value *ui.Signal[string]
}

type Input struct {
	rows        *ui.Signal[[]*row]
	nextID      int
	placeholder string
	addLabel    string
	removeLabel string
}

func New(values []string, placeholder, addLabel, removeLabel string) *Input {
	input := &Input{
		rows:        ui.NewSignalFunc[[]*row](nil, nil),
		placeholder: placeholder,
		addLabel:    addLabel,
		removeLabel: removeLabel,
	}
	rows := make([]*row, 0, len(values))
	for _, value := range values {
		rows = append(rows, input.newRow(value))
	}
	if len(rows) == 0 {
		rows = append(rows, input.newRow(""))
	}
	input.rows.Set(rows)
	return input
}

func (i *Input) Render() {
	ui.Column().Style(inputListStyle).Children(func() {
		ui.For(i.rows, func(item *row) int { return item.id }, func(item *row) {
			ui.Row().Style(inputRowStyle).Children(func() {
				ui.TextInput(item.value).Placeholder(i.placeholder).Style(inputStyle)
				ui.Show(func() bool {
					return slices.IndexFunc(i.rows.Get(), func(current *row) bool { return current.id == item.id }) == 0
				}, func() {
					i.AddButton()
				})
				ui.Show(func() bool {
					return slices.IndexFunc(i.rows.Get(), func(current *row) bool { return current.id == item.id }) > 0
				}, func() {
					ui.Button("").Label(i.removeLabel).Tooltip(i.removeLabel).Style(actionStyle).Children(func() {
						ui.Icon(removeIcon).Style(actionIconStyle)
					}).OnClick(func() {
						i.remove(item.id)
					})
				})
			})
		})
	})
}

func (i *Input) AddButton() ui.Element {
	return ui.Button("").Label(i.addLabel).Style(addStyle).Children(func() {
		ui.Icon(addIcon).Style(actionIconStyle)
	}).OnClick(i.add)
}

func (i *Input) Values() []string {
	values := make([]string, 0, len(i.rows.Peek()))
	for _, item := range i.rows.Peek() {
		value := strings.TrimSpace(item.value.Peek())
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

func (i *Input) newRow(value string) *row {
	item := &row{id: i.nextID, value: ui.NewSignal(value)}
	i.nextID++
	return item
}

func (i *Input) add() {
	items := append(slices.Clone(i.rows.Peek()), i.newRow(""))
	i.rows.Set(items)
}

func (i *Input) remove(id int) {
	items := i.rows.Peek()
	index := slices.IndexFunc(items, func(item *row) bool { return item.id == id })
	if index < 0 || len(items) == 1 {
		return
	}
	i.rows.Set(slices.Delete(slices.Clone(items), index, index+1))
}
