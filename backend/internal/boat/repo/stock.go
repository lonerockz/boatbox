package repo

import (
	"context"

	"github.com/google/uuid"

	hbrepo "github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

// StockRepo reads and adjusts inventory quantities.
//
// This is the one place the Boatbox domain touches upstream's inventory. It
// deliberately goes through EntityRepository rather than raw SQL: Patch
// validates the quantity and calls publishMutationEvent, which is what makes the
// inventory screen refresh after a task consumes parts.
type StockRepo struct {
	entities *hbrepo.EntityRepository
}

func NewStockRepo(entities *hbrepo.EntityRepository) *StockRepo {
	return &StockRepo{entities: entities}
}

// QuantityOf returns how many of a part are aboard, and its name.
func (r *StockRepo) QuantityOf(ctx context.Context, groupID, entityID uuid.UUID) (float64, string, error) {
	entity, err := r.entities.GetOneByGroup(ctx, groupID, entityID)
	if err != nil {
		return 0, "", err
	}
	return entity.Quantity, entity.Name, nil
}

// Consume decrements a part's quantity by the amount used.
//
// The result may go NEGATIVE, deliberately. A negative count is a loud, honest
// signal that the inventory was wrong — the crew fitted a part the system did
// not know was aboard. Clamping at zero would hide that. Upstream permits it:
// validateQuantity rejects only NaN and Inf, and there is no >= 0 check on
// create, update or patch.
//
// Read-then-write is not atomic. Two crew completing tasks that consume the same
// part in the same instant could lose one decrement. With a handful of people on
// one boat that is not worth engineering around, but it is a real gap rather
// than an impossible one.
func (r *StockRepo) Consume(ctx context.Context, groupID, entityID uuid.UUID, used float64) error {
	entity, err := r.entities.GetOneByGroup(ctx, groupID, entityID)
	if err != nil {
		return err
	}

	remaining := entity.Quantity - used
	return r.entities.Patch(ctx, groupID, entityID, hbrepo.EntityPatch{
		ID:       entityID,
		Quantity: &remaining,
	})
}
