package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Todo struct {
	ent.Schema
}

func (Todo) Fields() []ent.Field {
	return []ent.Field{
		field.String("title"),
		field.String("scheduled_day").Default(""),
		field.String("scheduled_time").Default(""),
		field.String("status").Default("pending"),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (Todo) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "scheduled_day", "scheduled_time"),
	}
}
