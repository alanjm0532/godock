package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Setting stores one application or plugin setting as JSON text.
type Setting struct {
	ent.Schema
}

// Fields of the Setting entity.
func (Setting) Fields() []ent.Field {
	return []ent.Field{
		field.String("key").Unique(),
		field.Text("value"),
	}
}
