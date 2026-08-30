// Package mixins holds shared field sets for the Boatbox crew/task schemas.
//
// This intentionally duplicates the ~30 lines of upstream's
// internal/data/ent/schema/mixins rather than importing it. Our generated code
// should not depend on upstream package internals — if they restructure their
// mixins, our domain must not break. Isolation is the point.
package mixins

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
)

// BaseMixin gives every Boatbox table a UUID primary key and timestamps,
// matching the shape of upstream rows so the two domains read alike.
type BaseMixin struct {
	mixin.Schema
}

func (BaseMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.Time("created_at").
			Immutable().
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// GroupMixin scopes a row to one boat.
//
// Upstream models a group as a real ent edge; we cannot, because Group lives in
// the other ent package. A plain indexed UUID is the deliberate substitute.
// Every query MUST filter on this — an unscoped query leaks another boat's data.
type GroupMixin struct {
	mixin.Schema
}

func (GroupMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("group_id", uuid.UUID{}),
	}
}
