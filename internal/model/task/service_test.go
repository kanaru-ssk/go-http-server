package task_test

import (
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/kanaru-ssk/go-http-server/internal/model/task"
)

func newService() *task.Service {
	return task.NewService(task.NewMemoryStore())
}

func TestServiceCreate(t *testing.T) {
	// synctest のバブル内では time.Now が 2000-01-01 00:00:00 UTC から始まる偽の時計になる。
	synctest.Test(t, func(t *testing.T) {
		s := newService()

		got, err := s.Create(t.Context(), "  buy milk  ")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		now := time.Now()
		if got.ID == uuid.Nil() {
			t.Error("ID is nil UUID")
		}
		if got.Title != "buy milk" {
			t.Errorf("Title = %q, want %q", got.Title, "buy milk")
		}
		if got.Status != task.StatusTodo {
			t.Errorf("Status = %q, want %q", got.Status, task.StatusTodo)
		}
		if !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
			t.Errorf("CreatedAt, UpdatedAt = %v, %v, want %v", got.CreatedAt, got.UpdatedAt, now)
		}

		stored, err := s.Get(t.Context(), got.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if stored != got {
			t.Errorf("Get = %+v, want %+v", stored, got)
		}
	})
}

func TestServiceCreateInvalidTitle(t *testing.T) {
	tests := map[string]string{
		"empty":       "",
		"only spaces": " \t\n",
		"too long":    strings.Repeat("あ", task.MaxTitleLength+1),
	}
	for name, title := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := newService().Create(t.Context(), title)
			if !errors.Is(err, task.ErrInvalid) {
				t.Errorf("Create(%q) error = %v, want %v", title, err, task.ErrInvalid)
			}
		})
	}
}

func TestServiceList(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService()

		got, err := s.List(t.Context())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("List = %v, want empty", got)
		}

		var want []task.Task
		for _, title := range []string{"first", "second", "third"} {
			created, err := s.Create(t.Context(), title)
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			want = append(want, created)
			time.Sleep(time.Second)
		}

		got, err = s.List(t.Context())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(got) != len(want) {
			t.Fatalf("List returned %d tasks, want %d", len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("List[%d] = %+v, want %+v", i, got[i], want[i])
			}
		}
	})
}

func TestServiceUpdate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService()
		created, err := s.Create(t.Context(), "draft")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		time.Sleep(time.Minute)

		// 指定したフィールドだけが更新される。
		got, err := s.Update(t.Context(), created.ID, task.Patch{Status: new(task.StatusDone)})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		want := created
		want.Status = task.StatusDone
		want.UpdatedAt = time.Now()
		if got != want {
			t.Errorf("Update = %+v, want %+v", got, want)
		}

		got, err = s.Update(t.Context(), created.ID, task.Patch{Title: new(" final ")})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		want.Title = "final"
		if got != want {
			t.Errorf("Update = %+v, want %+v", got, want)
		}
	})
}

func TestServiceUpdateInvalid(t *testing.T) {
	s := newService()
	created, err := s.Create(t.Context(), "original")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// タイトルは正しいがステータスが不正な場合、タスクは一切変更されない。
	_, err = s.Update(t.Context(), created.ID, task.Patch{
		Title:  new("changed"),
		Status: new(task.Status("unknown")),
	})
	if !errors.Is(err, task.ErrInvalid) {
		t.Fatalf("Update error = %v, want %v", err, task.ErrInvalid)
	}

	got, err := s.Get(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != created {
		t.Errorf("task was modified: got %+v, want %+v", got, created)
	}
}

func TestServiceDelete(t *testing.T) {
	s := newService()
	created, err := s.Create(t.Context(), "temporary")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := s.Delete(t.Context(), created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(t.Context(), created.ID); !errors.Is(err, task.ErrNotFound) {
		t.Errorf("Get after Delete error = %v, want %v", err, task.ErrNotFound)
	}
}

func TestServiceNotFound(t *testing.T) {
	s := newService()
	id := uuid.NewV7()

	if _, err := s.Get(t.Context(), id); !errors.Is(err, task.ErrNotFound) {
		t.Errorf("Get error = %v, want %v", err, task.ErrNotFound)
	}
	if _, err := s.Update(t.Context(), id, task.Patch{}); !errors.Is(err, task.ErrNotFound) {
		t.Errorf("Update error = %v, want %v", err, task.ErrNotFound)
	}
	if err := s.Delete(t.Context(), id); !errors.Is(err, task.ErrNotFound) {
		t.Errorf("Delete error = %v, want %v", err, task.ErrNotFound)
	}
}
