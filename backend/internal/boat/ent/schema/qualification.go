package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/schema/mixins"
)

// Qualification is a capability a crew member can be signed off on — "Diesel
// Engine", "Rigging", "Medical", "Helm". Tasks may require one, which is how
// the work list decides who can be assigned what.
type Qualification struct {
	ent.Schema
}

func (Qualification) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (Qualification) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("description").
			MaxLen(1000).
			Optional(),
	}
}

func (Qualification) Edges() []ent.Edge {
	return []ent.Edge{
		// Back-reference so we can answer "is this qualification in use?"
		// before offering to delete it.
		edge.From("tasks", Task.Type).
			Ref("required_qualification"),
		edge.From("crew", CrewQualification.Type).
			Ref("qualification"),
	}
}

func (Qualification) Indexes() []ent.Index {
	return []ent.Index{
		// Every read is group-scoped, so this is the index that matters.
		index.Fields("group_id"),
		// One "Diesel Engine" per boat; two would silently split assignments.
		index.Fields("group_id", "name").Unique(),
	}
}
