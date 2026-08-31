package repo

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newCrewQualRepos(t *testing.T) (*CrewQualificationsRepo, *QualificationsRepo, uuid.UUID, uuid.UUID) {
	t.Helper()
	client, groupA, groupB := newTestClient(t)
	return NewCrewQualificationsRepo(client), NewQualificationsRepo(client), groupA, groupB
}

func TestGrantAndList(t *testing.T) {
	cq, quals, groupA, _ := newCrewQualRepos(t)
	ctx := context.Background()

	q, err := quals.Create(ctx, groupA, QualificationCreate{Name: "Diesel Engine"})
	if err != nil {
		t.Fatalf("Create qualification: %v", err)
	}

	crew := uuid.New()
	got, err := cq.Grant(ctx, groupA, CrewQualificationGrant{
		UserID:          crew,
		QualificationID: q.ID,
		Notes:           "Signed off by skipper",
	})
	if err != nil {
		t.Fatalf("Grant: %v", err)
	}
	if got.Expired {
		t.Fatal("a sign-off with no expiry must never read as expired")
	}
	if got.QualificationName != "Diesel Engine" {
		t.Fatalf("qualificationName = %q, want the denormalised name", got.QualificationName)
	}

	list, err := cq.GetForUser(ctx, groupA, crew)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("got %d sign-offs, want 1", len(list))
	}
}

// TestGrantIsIdempotent covers renewal: signing someone off again must update
// the existing row, not stack a second one with a different expiry — two rows
// would make "is this person current?" ambiguous.
func TestGrantIsIdempotent(t *testing.T) {
	cq, quals, groupA, _ := newCrewQualRepos(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, groupA, QualificationCreate{Name: "Medical"})
	crew := uuid.New()

	past := time.Now().Add(-24 * time.Hour)
	if _, err := cq.Grant(ctx, groupA, CrewQualificationGrant{
		UserID: crew, QualificationID: q.ID, ExpiresAt: &past,
	}); err != nil {
		t.Fatalf("first Grant: %v", err)
	}

	future := time.Now().Add(365 * 24 * time.Hour)
	renewed, err := cq.Grant(ctx, groupA, CrewQualificationGrant{
		UserID: crew, QualificationID: q.ID, ExpiresAt: &future,
	})
	if err != nil {
		t.Fatalf("renewal Grant: %v", err)
	}
	if renewed.Expired {
		t.Fatal("renewed sign-off still reads as expired")
	}

	list, _ := cq.GetForUser(ctx, groupA, crew)
	if len(list) != 1 {
		t.Fatalf("renewal created %d rows, want 1", len(list))
	}
}

// TestIsQualifiedRespectsExpiry is the gate's core: a lapsed ticket must not
// count, or recording expiry is pointless.
func TestIsQualifiedRespectsExpiry(t *testing.T) {
	cq, quals, groupA, _ := newCrewQualRepos(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, groupA, QualificationCreate{Name: "Radio"})
	current, lapsed, never := uuid.New(), uuid.New(), uuid.New()

	future := time.Now().Add(30 * 24 * time.Hour)
	past := time.Now().Add(-time.Hour)

	if _, err := cq.Grant(ctx, groupA, CrewQualificationGrant{UserID: current, QualificationID: q.ID, ExpiresAt: &future}); err != nil {
		t.Fatalf("grant current: %v", err)
	}
	if _, err := cq.Grant(ctx, groupA, CrewQualificationGrant{UserID: lapsed, QualificationID: q.ID, ExpiresAt: &past}); err != nil {
		t.Fatalf("grant lapsed: %v", err)
	}
	if _, err := cq.Grant(ctx, groupA, CrewQualificationGrant{UserID: never, QualificationID: q.ID}); err != nil {
		t.Fatalf("grant non-expiring: %v", err)
	}

	cases := []struct {
		name string
		user uuid.UUID
		want bool
	}{
		{"in date", current, true},
		{"lapsed", lapsed, false},
		{"never expires", never, true},
		{"no sign-off at all", uuid.New(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := cq.IsQualified(ctx, groupA, tc.user, q.ID)
			if err != nil {
				t.Fatalf("IsQualified: %v", err)
			}
			if got != tc.want {
				t.Fatalf("IsQualified = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCrewQualificationGroupScoping(t *testing.T) {
	cq, quals, groupA, groupB := newCrewQualRepos(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, groupA, QualificationCreate{Name: "Rigging"})
	crew := uuid.New()
	granted, err := cq.Grant(ctx, groupA, CrewQualificationGrant{UserID: crew, QualificationID: q.ID})
	if err != nil {
		t.Fatalf("Grant: %v", err)
	}

	if _, err := cq.Get(ctx, groupB, granted.ID); err == nil {
		t.Fatal("group B read group A's sign-off")
	}
	affected, err := cq.Revoke(ctx, groupB, granted.ID)
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if affected != 0 {
		t.Fatalf("group B revoked %d of group A's sign-offs", affected)
	}

	// The gate must not leak across boats either.
	ok, err := cq.IsQualified(ctx, groupB, crew, q.ID)
	if err != nil {
		t.Fatalf("IsQualified: %v", err)
	}
	if ok {
		t.Fatal("group B saw group A's sign-off as qualifying")
	}
}

// TestRevokeCascadesFromQualification: deleting the qualification itself should
// take its sign-offs with it, unlike tasks which merely lose the requirement.
func TestSignOffsCascadeOnQualificationDelete(t *testing.T) {
	cq, quals, groupA, _ := newCrewQualRepos(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, groupA, QualificationCreate{Name: "Helm"})
	crew := uuid.New()
	if _, err := cq.Grant(ctx, groupA, CrewQualificationGrant{UserID: crew, QualificationID: q.ID}); err != nil {
		t.Fatalf("Grant: %v", err)
	}

	if _, err := quals.Delete(ctx, groupA, q.ID); err != nil {
		t.Fatalf("Delete qualification: %v", err)
	}

	list, err := cq.GetForUser(ctx, groupA, crew)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("got %d orphaned sign-offs, want 0", len(list))
	}
}
