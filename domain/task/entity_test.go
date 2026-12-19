package task

import (
	"errors"
	"testing"
	"time"
)

func TestTask_UpdateTitle(t *testing.T) {
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("valid title updates Title and UpdatedAt", func(t *testing.T) {
		task := &Task{Title: "before", UpdatedAt: old}
		if err := task.UpdateTitle("  after  "); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if task.Title != "after" {
			t.Errorf("Title = %q, want %q", task.Title, "after")
		}
		if !task.UpdatedAt.After(old) {
			t.Errorf("UpdatedAt was not updated: %v", task.UpdatedAt)
		}
	})

	t.Run("invalid title returns ErrInvalidTitle and keeps state", func(t *testing.T) {
		task := &Task{Title: "before", UpdatedAt: old}
		err := task.UpdateTitle("   ")
		if !errors.Is(err, ErrInvalidTitle) {
			t.Fatalf("err = %v, want ErrInvalidTitle", err)
		}
		if task.Title != "before" || !task.UpdatedAt.Equal(old) {
			t.Errorf("task was modified on error: %+v", task)
		}
	})
}

func TestTask_UpdateStatus(t *testing.T) {
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("valid status updates Status and UpdatedAt", func(t *testing.T) {
		task := &Task{Status: StatusTodo, UpdatedAt: old}
		if err := task.UpdateStatus(StatusDone); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if task.Status != StatusDone {
			t.Errorf("Status = %q, want %q", task.Status, StatusDone)
		}
		if !task.UpdatedAt.After(old) {
			t.Errorf("UpdatedAt was not updated: %v", task.UpdatedAt)
		}
	})

	t.Run("invalid status returns ErrInvalidStatus and keeps state", func(t *testing.T) {
		task := &Task{Status: StatusTodo, UpdatedAt: old}
		err := task.UpdateStatus(Status("INVALID"))
		if !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("err = %v, want ErrInvalidStatus", err)
		}
		if task.Status != StatusTodo || !task.UpdatedAt.Equal(old) {
			t.Errorf("task was modified on error: %+v", task)
		}
	})
}
