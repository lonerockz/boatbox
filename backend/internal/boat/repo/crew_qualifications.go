package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/crewqualification"
)

// CrewQualificationOut is a crew member's sign-off on a capability.
type CrewQualificationOut struct {
	ID              uuid.UUID  `json:"id"`
	UserID          uuid.UUID  `json:"userId"`
	QualificationID uuid.UUID  `json:"qualificationId"`
	GrantedAt       time.Time  `json:"grantedAt"`
	ExpiresAt       *time.Time `json:"expiresAt"`
	Notes           string     `json:"notes"`

	// QualificationName is denormalised for display so the UI does not have to
	// join a separate lookup for every row.
	QualificationName string `json:"qualificationName"`

	// Expired is computed at read time rather than stored — a stored flag would
	// be wrong the moment the clock passed it with nobody looking.
	Expired bool `json:"expired"`
}

// CrewQualificationGrant signs a crew member off on a capability.
type CrewQualificationGrant struct {
	UserID          uuid.UUID  `json:"userId"          validate:"required"`
	QualificationID uuid.UUID  `json:"qualificationId" validate:"required"`
	GrantedAt       *time.Time `json:"grantedAt"`
	ExpiresAt       *time.Time `json:"expiresAt"`
	Notes           string     `json:"notes"           validate:"max=1000"`
}

// CrewQualificationsRepo records who is signed off on what.
type CrewQualificationsRepo struct {
	db *ent.Client
}

func NewCrewQualificationsRepo(db *ent.Client) *CrewQualificationsRepo {
	return &CrewQualificationsRepo{db: db}
}

func mapCrewQualification(cq *ent.CrewQualification, now time.Time) CrewQualificationOut {
	out := CrewQualificationOut{
		ID:              cq.ID,
		UserID:          cq.UserID,
		QualificationID: cq.QualificationID,
		GrantedAt:       cq.GrantedAt,
		ExpiresAt:       cq.ExpiresAt,
		Notes:           cq.Notes,
		Expired:         cq.ExpiresAt != nil && cq.ExpiresAt.Before(now),
	}
	if cq.Edges.Qualification != nil {
		out.QualificationName = cq.Edges.Qualification.Name
	}
	return out
}

// GetAll returns every sign-off for the boat.
func (r *CrewQualificationsRepo) GetAll(ctx context.Context, groupID uuid.UUID) ([]CrewQualificationOut, error) {
	return r.query(ctx, groupID, nil)
}

// GetForUser returns one crew member's sign-offs.
func (r *CrewQualificationsRepo) GetForUser(ctx context.Context, groupID, userID uuid.UUID) ([]CrewQualificationOut, error) {
	return r.query(ctx, groupID, &userID)
}

func (r *CrewQualificationsRepo) query(ctx context.Context, groupID uuid.UUID, userID *uuid.UUID) ([]CrewQualificationOut, error) {
	q := r.db.CrewQualification.Query().
		Where(crewqualification.GroupID(groupID)).
		WithQualification()

	if userID != nil {
		q = q.Where(crewqualification.UserID(*userID))
	}

	rows, err := q.Order(ent.Asc(crewqualification.FieldExpiresAt)).All(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	out := make([]CrewQualificationOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapCrewQualification(row, now))
	}
	return out, nil
}

// Grant signs a crew member off, or updates an existing sign-off.
//
// Renewals update in place rather than inserting a second row: two rows with
// different expiry dates would make "is this person current?" ambiguous, and
// the unique index forbids it anyway.
func (r *CrewQualificationsRepo) Grant(ctx context.Context, groupID uuid.UUID, data CrewQualificationGrant) (CrewQualificationOut, error) {
	grantedAt := time.Now()
	if data.GrantedAt != nil {
		grantedAt = *data.GrantedAt
	}

	existing, err := r.db.CrewQualification.Query().
		Where(
			crewqualification.GroupID(groupID),
			crewqualification.UserID(data.UserID),
			crewqualification.QualificationID(data.QualificationID),
		).
		Only(ctx)

	switch {
	case err == nil:
		upd := existing.Update().
			SetGrantedAt(grantedAt).
			SetNotes(data.Notes)
		if data.ExpiresAt != nil {
			upd = upd.SetExpiresAt(*data.ExpiresAt)
		} else {
			upd = upd.ClearExpiresAt()
		}
		row, err := upd.Save(ctx)
		if err != nil {
			return CrewQualificationOut{}, err
		}
		return r.Get(ctx, groupID, row.ID)

	case ent.IsNotFound(err):
		row, err := r.db.CrewQualification.Create().
			SetGroupID(groupID).
			SetUserID(data.UserID).
			SetQualificationID(data.QualificationID).
			SetGrantedAt(grantedAt).
			SetNillableExpiresAt(data.ExpiresAt).
			SetNotes(data.Notes).
			Save(ctx)
		if err != nil {
			return CrewQualificationOut{}, err
		}
		return r.Get(ctx, groupID, row.ID)

	default:
		return CrewQualificationOut{}, err
	}
}

// Get returns one sign-off, scoped to the group.
func (r *CrewQualificationsRepo) Get(ctx context.Context, groupID, id uuid.UUID) (CrewQualificationOut, error) {
	row, err := r.db.CrewQualification.Query().
		Where(
			crewqualification.ID(id),
			crewqualification.GroupID(groupID),
		).
		WithQualification().
		Only(ctx)
	if err != nil {
		return CrewQualificationOut{}, err
	}
	return mapCrewQualification(row, time.Now()), nil
}

// Revoke removes a sign-off.
func (r *CrewQualificationsRepo) Revoke(ctx context.Context, groupID, id uuid.UUID) (int, error) {
	return r.db.CrewQualification.Delete().
		Where(
			crewqualification.ID(id),
			crewqualification.GroupID(groupID),
		).
		Exec(ctx)
}

// IsQualified reports whether a crew member currently holds a valid
// qualification — held, and either non-expiring or not yet lapsed.
//
// This is the check task assignment gates on, so "expired" must mean "not
// qualified": a lapsed ticket that still counted would defeat the point of
// recording expiry at all.
func (r *CrewQualificationsRepo) IsQualified(ctx context.Context, groupID, userID, qualificationID uuid.UUID) (bool, error) {
	return r.db.CrewQualification.Query().
		Where(
			crewqualification.GroupID(groupID),
			crewqualification.UserID(userID),
			crewqualification.QualificationID(qualificationID),
			crewqualification.Or(
				crewqualification.ExpiresAtIsNil(),
				crewqualification.ExpiresAtGT(time.Now()),
			),
		).
		Exist(ctx)
}
