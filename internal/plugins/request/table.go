package request

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type field struct {
	key, value *ui.Signal[string]
}

func newField(p pair) *field {
	return &field{ui.NewSignal(p.key), ui.NewSignal(p.value)}
}

type table struct {
	rows     *ui.Signal[[]*field]
	onChange func([]pair)
}

func newTable(onChange func([]pair)) *table {
	return &table{rows: ui.NewSignalFunc[[]*field](nil, nil), onChange: onChange}
}

func (t *table) reset(values []pair) {
	rows := make([]*field, 0, len(values)+1)
	for _, p := range values {
		rows = append(rows, newField(p))
	}
	t.rows.Set(append(rows, newField(pair{})))
}

func (t *table) values() []pair {
	var out []pair
	for _, row := range t.rows.Peek() {
		p := pair{row.key.Peek(), row.value.Peek()}
		if p != (pair{}) {
			out = append(out, p)
		}
	}
	return out
}

func (t *table) changed() {
	rows := t.rows.Peek()
	last := rows[len(rows)-1]
	if last.key.Peek() != "" || last.value.Peek() != "" {
		t.rows.Set(append(slices.Clone(rows), newField(pair{})))
	}
	if t.onChange != nil {
		t.onChange(t.values())
	}
}

func (t *table) view() {
	ui.Column().Style(tableStyle).Children(func() {
		ui.For(t.rows, func(row *field) *field { return row }, func(row *field) {
			ui.Row().Style(rowStyle).Children(func() {
				ui.TextInput(row.key).Placeholder(message("key")).Label(message("key")).OnChange(t.changed).Style(cellStyle)
				ui.Divider()
				ui.TextInput(row.value).Placeholder(message("value")).Label(message("value")).OnChange(t.changed).Style(cellStyle)
				ui.Button("×").Label(message("remove")).Style(removeStyle).Disabled(func() bool {
					rows := t.rows.Get()
					return row == rows[len(rows)-1]
				}).OnClick(func() {
					rows := slices.Clone(t.rows.Peek())
					i := slices.Index(rows, row)
					t.rows.Set(slices.Delete(rows, i, i+1))
					t.changed()
				})
			})
			ui.Divider()
		})
	})
}
