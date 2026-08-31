package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/schema/mixins"
)

// CrewQualification records that a crew member holds a qualification.
//
// expires_at is what makes this more than a join table: STCW tickets, medical
// certificates and radio licences lapse, and a lapsed ticket is exactly the
// thing you forget about until it matters.
type CrewQualification struct {
	ent.Schema
}

func (CrewQualification) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (CrewQualification) Fields() []ent.Field {
	return []ent.Field{
		// Soft reference to upstream's users table.
		field.UUID("user_id", uuid.UUID{}),

		field.UUID("qualification_id", uuid.UUID{}),

		field.Time("granted_at").
			Default(time.Now),

		// nil means it never expires. Not every capability is a certificate.
		field.Time("expires_at").
			Optional().
			Nillable(),

		field.Text("notes").
			MaxLen(1000).
			Optional(),
	}
}

func (CrewQualification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("qualification", Qualification.Type).
			Field("qualification_id").
			Unique().
			Required().
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
	}
}

func (CrewQualification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id"),
		index.Fields("group_id", "user_id"),
		// One record per crew member per qualification. Renewals update the
		// existing row rather than stacking duplicates with different expiries,
		// which would make "is this person current?" ambiguous.
		index.Fields("group_id", "user_id", "qualification_id").Unique(),
	}
}
