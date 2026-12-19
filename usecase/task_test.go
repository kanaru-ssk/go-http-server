package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kanaru-ssk/go-http-server/domain/task"
	"github.com/kanaru-ssk/go-http-server/infrastructure/memory"
	memorytask "github.com/kanaru-ssk/go-http-server/infrastructure/memory/task"
	"github.com/kanaru-ssk/go-http-server/lib/id"
)

func newTestTaskUseCase(tasks map[string]*task.Task) *TaskUseCase {
	return NewTaskUseCase(
		memory.NewTxManager(nil),
		task.NewFactory(id.SecureGenerator{}),
		memorytask.NewRepository(tasks),
	)
}

func TestTaskUseCase_Update(t *testing.T) {
	ctx := context.Background()
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	newTasks := func() map[string]*task.Task {
		return map[string]*task.Task{
			"id_01": {ID: "id_01", Title: "before", Status: task.StatusTodo, CreatedAt: old, UpdatedAt: old},
		}
	}

	t.Run("updates title, status and UpdatedAt", func(t *testing.T) {
		tasks := newTasks()
		u := newTestTaskUseCase(tasks)

		got, err := u.Update(ctx, "id_01", "after", "DONE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Title != "after" || got.Status != task.StatusDone {
			t.Errorf("got = %+v", got)
		}
		if !got.UpdatedAt.After(old) {
			t.Errorf("UpdatedAt was not updated: %v", got.UpdatedAt)
		}
		if !got.CreatedAt.Equal(old) {
			t.Errorf("CreatedAt changed: %v", got.CreatedAt)
		}
		if stored := tasks["id_01"]; stored.Title != "after" || stored.Status != task.StatusDone {
			t.Errorf("stored = %+v", stored)
		}
	})

	tests := []struct {
		name    string
		id      string
		title   string
		status  string
		wantErr error
	}{
		{"invalid id", " ", "after", "DONE", task.ErrInvalidID},
		{"invalid title", "id_01", " ", "DONE", task.ErrInvalidTitle},
		{"invalid status", "id_01", "after", "INVALID", task.ErrInvalidStatus},
		{"not found", "id_99", "after", "DONE", task.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks := newTasks()
			u := newTestTaskUseCase(tasks)

			got, err := u.Update(ctx, tt.id, tt.title, tt.status)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != nil {
				t.Errorf("got = %+v, want nil", got)
			}
			if stored := tasks["id_01"]; stored.Title != "before" || stored.Status != task.StatusTodo || !stored.UpdatedAt.Equal(old) {
				t.Errorf("stored task was modified: %+v", stored)
			}
		})
	}
}
