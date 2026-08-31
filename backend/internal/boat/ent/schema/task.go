package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/schema/mixins"
)

// Task is a job to be done aboard — "service the winch", "replace impeller".
//
// Two of its references are plain UUIDs rather than edges, because the targets
// live in upstream's ent package and cannot be reached from here:
//
//   - entity_id        the gear or stowage location the task concerns
//   - assigned_user_id the crew member responsible
//
// required_qualification IS a real edge, because Qualification is ours.
type Task struct {
	ent.Schema
}

func (Task) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			MaxLen(255).
			NotEmpty(),
		field.Text("description").
			MaxLen(2500).
			Optional(),

		field.Enum("status").
			Values("open", "in_progress", "blocked", "done", "cancelled").
			Default("open"),
		field.Enum("priority").
			Values("low", "normal", "high").
			Default("normal"),

		field.Time("due_date").
			Optional().
			Nillable(),
		field.Time("completed_at").
			Optional().
			Nillable(),

		// Soft reference to upstream's entities table (the winch, the locker).
		// No foreign key: ent cannot model it, and we do not want a task to
		// vanish silently because a piece of gear was archived.
		field.UUID("entity_id", uuid.UUID{}).
			Optional().
			Nillable(),

		// Soft reference to upstream's users table.
		field.UUID("assigned_user_id", uuid.UUID{}).
			Optional().
			Nillable(),

		field.UUID("required_qualification_id", uuid.UUID{}).
			Optional().
			Nillable(),

		// Sub-tasks are a plain parent/child link. Null means top-level; there
		// is no separate "is a subtask" concept.
		field.UUID("parent_task_id", uuid.UUID{}).
			Optional().
			Nillable(),

		// Absorbed from upstream's maintenance_entry, the one field it had that
		// we lacked.
		field.Float("cost").
			Default(0),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("required_qualification", Qualification.Type).
			Field("required_qualification_id").
			Unique().
			// Keep the task; just drop the requirement. Deleting a
			// qualification must never destroy the work list.
			Annotations(entsql.Annotation{OnDelete: entsql.SetNull}),
		edge.To("completions", TaskCompletion.Type).
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),

		// Deleting a parent promotes its children to top-level rather than
		// destroying them — losing real work because a grouping was tidied up
		// would be worse than an orphan.
		edge.To("subtasks", Task.Type).
			From("parent").
			Field("parent_task_id").
			Unique().
			Annotations(entsql.Annotation{OnDelete: entsql.SetNull}),

		edge.To("dependencies", TaskDependency.Type).
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
		edge.To("part_requirements", TaskPartRequirement.Type).
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
	}
}

func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id"),
		// The work-list query: open tasks for this boat, soonest first.
		index.Fields("group_id", "status", "due_date"),
		// "what am I on the hook for"
		index.Fields("group_id", "assigned_user_id"),
		// Listing a parent's children.
		index.Fields("group_id", "parent_task_id"),
	}
}
