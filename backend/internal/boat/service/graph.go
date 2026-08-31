package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// ErrCircularDependency is returned when a link would create a cycle, in either
// the dependency graph or the parent chain.
var ErrCircularDependency = errors.New("that would create a circular reference")

// ErrSelfReference is returned when a task is linked to itself.
var ErrSelfReference = errors.New("a task cannot reference itself")

// reaches reports whether `from` can reach `target` by following edges.
//
// Iterative rather than recursive on purpose: a cycle that somehow already
// exists in the data (hand-edited SQL, a restored backup from a buggy build)
// would blow the stack in a recursive walk. Here the visited set makes it
// terminate and return an answer instead of taking the server down.
func reaches(edges map[uuid.UUID][]uuid.UUID, from, target uuid.UUID) bool {
	visited := make(map[uuid.UUID]bool)
	stack := []uuid.UUID{from}

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if current == target {
			return true
		}
		if visited[current] {
			continue
		}
		visited[current] = true

		stack = append(stack, edges[current]...)
	}
	return false
}

// checkDependencyCycle rejects a prerequisite link that would close a loop.
//
// Adding "taskID waits for dependsOnID" is a cycle exactly when dependsOnID
// already reaches taskID through the existing graph — following that chain would
// come back round to the task we started from.
func (s *TaskService) checkDependencyCycle(ctx context.Context, groupID, taskID, dependsOnID uuid.UUID) error {
	if taskID == dependsOnID {
		return fmt.Errorf("%w: a task cannot depend on itself", ErrSelfReference)
	}

	edges, err := s.tasks.DependencyEdges(ctx, groupID)
	if err != nil {
		return err
	}

	if reaches(edges, dependsOnID, taskID) {
		return fmt.Errorf("%w: that prerequisite already depends on this task", ErrCircularDependency)
	}
	return nil
}

// checkParentCycle rejects a parent that is the task itself or one of its
// descendants.
//
// The parent graph is child -> parent, so walking up from the proposed parent
// must never arrive back at the task being re-parented.
func (s *TaskService) checkParentCycle(ctx context.Context, groupID, taskID, parentID uuid.UUID) error {
	if taskID == parentID {
		return fmt.Errorf("%w: a task cannot be its own parent", ErrSelfReference)
	}

	parents, err := s.tasks.ParentEdges(ctx, groupID)
	if err != nil {
		return err
	}

	// Walk up from the proposed parent. The visited set guards against a cycle
	// already present in the data rather than looping forever on it.
	visited := make(map[uuid.UUID]bool)
	for current := parentID; ; {
		if current == taskID {
			return fmt.Errorf("%w: that task is already below this one", ErrCircularDependency)
		}
		if visited[current] {
			// Pre-existing loop that does not involve taskID. Not this call's
			// problem to fix, but it must not hang.
			return nil
		}
		visited[current] = true

		next, ok := parents[current]
		if !ok {
			return nil // reached a top-level task
		}
		current = next
	}
}
