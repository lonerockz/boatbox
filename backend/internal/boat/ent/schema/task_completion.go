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

// TaskCompletion records that a task was done: who, when, and what they found.
//
// Separate from Task.completed_at because a recurring task is completed many
// times, and because the ship's record of who serviced what is worth keeping
// even after the task itself is edited or closed.
type TaskCompletion struct {
	ent.Schema
}

func (TaskCompletion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (TaskCompletion) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_id", uuid.UUID{}),

		// Soft reference to upstream's users table. Deliberately not nulled if
		// the user is removed — the record of who did the work stands.
		field.UUID("completed_by_user_id", uuid.UUID{}).
			Optional().
			Nillable(),

		field.Time("completed_at").
			Default(time.Now),
		field.Text("notes").
			MaxLen(2500).
			Optional(),
	}
}

func (TaskCompletion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).
			Field("task_id").
			Ref("completions").
			Required().
			Unique(),
		edge.To("parts_used", TaskPartUsage.Type).
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
	}
}

func (TaskCompletion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id"),
		index.Fields("task_id"),
	}
}
