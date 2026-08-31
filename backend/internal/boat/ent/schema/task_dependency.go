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

// TaskDependency records that one task must happen before another.
//
// Ordering only — it never prevents completion. See the blocked-state logic in
// internal/boat/service: a task with an unmet prerequisite is shown as blocked
// and says so, but the crew can still record work they actually did.
//
// Cycles are rejected at write time by the service layer; the database cannot
// express "no cycles" and a cyclic graph would make the blocked calculation
// non-terminating.
type TaskDependency struct {
	ent.Schema
}

func (TaskDependency) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		mixins.GroupMixin{},
	}
}

func (TaskDependency) Fields() []ent.Field {
	return []ent.Field{
		// The dependent task — the one that waits.
		field.UUID("task_id", uuid.UUID{}),
		// The prerequisite — the one that must happen first.
		field.UUID("depends_on_task_id", uuid.UUID{}),
	}
}

func (TaskDependency) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).
			Field("task_id").
			Ref("dependencies").
			Required().
			Unique(),
		edge.To("depends_on", Task.Type).
			Field("depends_on_task_id").
			Required().
			Unique().
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
	}
}

func (TaskDependency) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id"),
		index.Fields("task_id"),
		index.Fields("depends_on_task_id"),
		// One edge per pair; declaring the same prerequisite twice is noise.
		index.Fields("group_id", "task_id", "depends_on_task_id").Unique(),
	}
}
