// Package repo holds data access for the Boatbox crew/task domain.
package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/qualification"
)

// QualificationOut is the read model returned to callers.
type QualificationOut struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

// QualificationCreate is the write model.
type QualificationCreate struct {
	Name        string `json:"name"        validate:"required,max=255"`
	Description string `json:"description" validate:"max=1000"`
}

// QualificationsRepo reads and writes crew qualifications.
//
// Every method takes a groupID and every query filters on it. Upstream models
// group ownership as an ent edge; we cannot, because Group lives in the other
// ent package, so the scoping is our responsibility on each call. A method that
// forgets it leaks another boat's data.
type QualificationsRepo struct {
	db *ent.Client
}

func NewQualificationsRepo(db *ent.Client) *QualificationsRepo {
	return &QualificationsRepo{db: db}
}

func mapQualification(q *ent.Qualification) QualificationOut {
	return QualificationOut{
		ID:          q.ID,
		Name:        q.Name,
		Description: q.Description,
	}
}

// GetAll returns every qualification belonging to the group, name-ordered.
func (r *QualificationsRepo) GetAll(ctx context.Context, groupID uuid.UUID) ([]QualificationOut, error) {
	rows, err := r.db.Qualification.Query().
		Where(qualification.GroupID(groupID)).
		Order(ent.Asc(qualification.FieldName)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]QualificationOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapQualification(row))
	}
	return out, nil
}

// Get returns one qualification, scoped to the group so an ID from another
// boat cannot be read by guessing it.
func (r *QualificationsRepo) Get(ctx context.Context, groupID, id uuid.UUID) (QualificationOut, error) {
	row, err := r.db.Qualification.Query().
		Where(
			qualification.ID(id),
			qualification.GroupID(groupID),
		).
		Only(ctx)
	if err != nil {
		return QualificationOut{}, err
	}
	return mapQualification(row), nil
}

// Create adds a qualification to the group.
func (r *QualificationsRepo) Create(ctx context.Context, groupID uuid.UUID, data QualificationCreate) (QualificationOut, error) {
	row, err := r.db.Qualification.Create().
		SetGroupID(groupID).
		SetName(data.Name).
		SetDescription(data.Description).
		Save(ctx)
	if err != nil {
		return QualificationOut{}, err
	}
	return mapQualification(row), nil
}

// Delete removes a qualification, scoped to the group. Returns the number of
// rows affected so callers can distinguish "not found" from "not yours" — both
// are zero, which is deliberate: it leaks nothing about other boats.
func (r *QualificationsRepo) Delete(ctx context.Context, groupID, id uuid.UUID) (int, error) {
	return r.db.Qualification.Delete().
		Where(
			qualification.ID(id),
			qualification.GroupID(groupID),
		).
		Exec(ctx)
}
