package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/schema/mixins"
)

// TaskPartUsage is what was actually consumed on one occasion.
//
// It hangs off the COMPLETION rather than the task on purpose: a recurring job
// completed five times has five independent records of what it took. Attaching
// it to the task would collapse them into one and lose the history — which is
// the whole point of keeping a ship's record.
//
// Deliberately allowed to disagree with TaskPartRequirement. The requirement is
// what someone expected; this is what happened.
type TaskPartUsage struct {
	ent.Schema
}

func (TaskPartUsage) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (TaskPartUsage) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_completion_id", uuid.UUID{}),

		// Soft reference to upstream's entities table. Not nulled if the part is
		// later deleted — the record of what was fitted stands regardless.
		field.UUID("entity_id", uuid.UUID{}),

		field.Float("quantity").
			Default(1),
	}
}

func (TaskPartUsage) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("completion", TaskCompletion.Type).
			Field("task_completion_id").
			Ref("parts_used").
			Required().
			Unique(),
	}
}

func (TaskPartUsage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id"),
		index.Fields("task_completion_id"),
	}
}
