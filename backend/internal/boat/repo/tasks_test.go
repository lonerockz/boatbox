package repo

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/task"
)

func newTasksRepo(t *testing.T) (*TasksRepo, uuid.UUID, uuid.UUID) {
	t.Helper()
	client, groupA, groupB := newTestClient(t)
	return NewTasksRepo(client), groupA, groupB
}

func TestTaskCreateDefaults(t *testing.T) {
	r, groupA, _ := newTasksRepo(t)
	ctx := context.Background()

	got, err := r.Create(ctx, groupA, TaskCreate{Title: "Service the winch"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Status != string(task.StatusOpen) {
		t.Fatalf("status = %q, want open", got.Status)
	}
	if got.Priority != string(task.PriorityNormal) {
		t.Fatalf("priority = %q, want normal", got.Priority)
	}
	if got.CompletedAt != nil {
		t.Fatal("a new task should not be completed")
	}
}

// TestTaskLinksToInventory covers the soft reference into the other domain:
// no foreign key, so any UUID is accepted and the linkage is the caller's
// business.
func TestTaskLinksToInventory(t *testing.T) {
	r, groupA, _ := newTasksRepo(t)
	ctx := context.Background()

	winch := uuid.New()
	got, err := r.Create(ctx, groupA, TaskCreate{
		Title:    "Grease the primary winch",
		EntityID: &winch,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.EntityID == nil || *got.EntityID != winch {
		t.Fatalf("entityId = %v, want %v", got.EntityID, winch)
	}

	filtered, err := r.GetAll(ctx, groupA, TaskQuery{EntityID: &winch})
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(filtered) != 1 {
		t.Fatalf("got %d tasks for the winch, want 1", len(filtered))
	}
}

// TestCompleteIsAtomic is the important one: the completion record and the
// status change must land together, or the work list lies about what is
// outstanding.
func TestCompleteIsAtomic(t *testing.T) {
	r, groupA, _ := newTasksRepo(t)
	ctx := context.Background()

	created, err := r.Create(ctx, groupA, TaskCreate{Title: "Replace impeller"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	crew := uuid.New()
	completion, err := r.Complete(ctx, groupA, created.ID, &crew, TaskComplete{
		Notes: "Spare used from the engine bay locker",
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if completion.CompletedByUserID == nil || *completion.CompletedByUserID != crew {
		t.Fatal("completion did not record who did the work")
	}

	after, err := r.Get(ctx, groupA, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if after.Status != string(task.StatusDone) {
		t.Fatalf("status = %q, want done", after.Status)
	}
	if after.CompletedAt == nil {
		t.Fatal("completed task has no completedAt stamp")
	}

	history, err := r.Completions(ctx, groupA, created.ID)
	if err != nil {
		t.Fatalf("Completions: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("got %d completions, want 1", len(history))
	}
}

// TestReopenClearsCompletedAt guards against a reopened task still reading as
// finished on the dashboard.
func TestReopenClearsCompletedAt(t *testing.T) {
	r, groupA, _ := newTasksRepo(t)
	ctx := context.Background()

	created, _ := r.Create(ctx, groupA, TaskCreate{Title: "Check bilge pump"})
	if _, err := r.Complete(ctx, groupA, created.ID, nil, TaskComplete{}); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	reopened, err := r.Update(ctx, groupA, created.ID, TaskUpdate{
		Title:  "Check bilge pump",
		Status: string(task.StatusOpen),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if reopened.CompletedAt != nil {
		t.Fatal("reopened task still carries a completedAt stamp")
	}
}

func TestOpenOnlyExcludesFinished(t *testing.T) {
	r, groupA, _ := newTasksRepo(t)
	ctx := context.Background()

	open, _ := r.Create(ctx, groupA, TaskCreate{Title: "Open one"})
	done, _ := r.Create(ctx, groupA, TaskCreate{Title: "Done one"})
	if _, err := r.Complete(ctx, groupA, done.ID, nil, TaskComplete{}); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	got, err := r.GetAll(ctx, groupA, TaskQuery{OpenOnly: true})
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(got) != 1 || got[0].ID != open.ID {
		t.Fatalf("open-only returned %+v, want just the open task", got)
	}
}

// TestTaskGroupScoping mirrors the qualifications test: holding a valid ID from
// another boat must not grant read, write, delete or completion.
func TestTaskGroupScoping(t *testing.T) {
	r, groupA, groupB := newTasksRepo(t)
	ctx := context.Background()

	mine, err := r.Create(ctx, groupA, TaskCreate{Title: "Private to boat A"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := r.Get(ctx, groupB, mine.ID); err == nil {
		t.Fatal("group B read group A's task")
	}
	if _, err := r.Update(ctx, groupB, mine.ID, TaskUpdate{Title: "hijacked"}); err == nil {
		t.Fatal("group B updated group A's task")
	}
	if _, err := r.Complete(ctx, groupB, mine.ID, nil, TaskComplete{}); err == nil {
		t.Fatal("group B completed group A's task")
	}

	affected, err := r.Delete(ctx, groupB, mine.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if affected != 0 {
		t.Fatalf("group B deleted %d of group A's tasks", affected)
	}

	// And group A's task is untouched by all that.
	still, err := r.Get(ctx, groupA, mine.ID)
	if err != nil {
		t.Fatalf("original task damaged: %v", err)
	}
	if still.Title != "Private to boat A" {
		t.Fatalf("title = %q, want unchanged", still.Title)
	}
}

func TestDueBeforeFilter(t *testing.T) {
	r, groupA, _ := newTasksRepo(t)
	ctx := context.Background()

	soon := time.Now().Add(24 * time.Hour)
	later := time.Now().Add(30 * 24 * time.Hour)

	if _, err := r.Create(ctx, groupA, TaskCreate{Title: "Due soon", DueDate: &soon}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := r.Create(ctx, groupA, TaskCreate{Title: "Due later", DueDate: &later}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	cutoff := time.Now().Add(7 * 24 * time.Hour)
	got, err := r.GetAll(ctx, groupA, TaskQuery{DueBefore: &cutoff})
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(got) != 1 || got[0].Title != "Due soon" {
		t.Fatalf("got %+v, want only the soon-due task", got)
	}
}
