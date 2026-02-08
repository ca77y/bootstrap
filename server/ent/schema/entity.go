package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
)

type EntityMixin struct {
	mixin.Schema
}

func (EntityMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.Nil).
			Default(uuid.New).
			Annotations(
				entsql.DefaultExpr("gen_random_uuid()"),
			),
	}
}

type TemporalEntityMixin struct {
	mixin.Schema
}

func (TemporalEntityMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("createdAt").
			Immutable().
			Default(time.Now).
			Annotations(
				entsql.DefaultExpr("NOW()"),
			),
		field.Time("updatedAt").
			Default(time.Now).
			UpdateDefault(time.Now).
			Annotations(
				entsql.DefaultExpr("NOW()"),
			),
		field.Time("deletedAt").
			Optional(),
	}
}
