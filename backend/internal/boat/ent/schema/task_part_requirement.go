package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/schema/mixins"
)

// TaskPartRequirement is a part the job is expected to need.
//
// This is the plan, not the record. What was actually consumed is captured at
// completion time in TaskPartUsage, because crew improvise: they use fewer, or
// more, or something nobody anticipated.
type TaskPartRequirement struct {
	ent.Schema
}

func (TaskPartRequirement) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (TaskPartRequirement) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_id", uuid.UUID{}),

		// Soft reference to upstream's entities table — the spare itself. No
		// foreign key: archiving a part must not silently delete the plan for a
		// job that still needs it.
		field.UUID("entity_id", uuid.UUID{}),

		// Float to match entities.quantity, which is also a float (upstream
		// allows fractional quantities such as metres of hose).
		field.Float("quantity").
			Default(1),
	}
}

func (TaskPartRequirement) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).
			Field("task_id").
			Ref("part_requirements").
			Required().
			Unique(),
	}
}

func (TaskPartRequirement) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id"),
		index.Fields("task_id"),
		// One row per part per task; quantities are edited, not stacked.
		index.Fields("group_id", "task_id", "entity_id").Unique(),
	}
}
