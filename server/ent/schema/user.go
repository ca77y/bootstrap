package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type UserEntity struct {
	ent.Schema
}

func (UserEntity) Mixin() []ent.Mixin {
	return []ent.Mixin{
		EntityMixin{},
		TemporalEntityMixin{},
	}
}

func (UserEntity) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").NotEmpty(),
		field.String("firstName").Optional(),
		field.String("lastName").Optional(),
	}
}

func (UserEntity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").Unique(),
	}
}

func (UserEntity) Edges() []ent.Edge {
	return nil
}
