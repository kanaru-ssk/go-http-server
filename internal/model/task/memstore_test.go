package task_test

import (
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/kanaru-ssk/go-http-server/internal/model/task"
)

// Update は読み取りから保存までをアトミックに行うため、
// 並行して呼び出しても更新が失われない。
func TestMemoryStoreConcurrentUpdate(t *testing.T) {
	store := task.NewMemoryStore()
	id := uuid.NewV7()
	if err := store.Create(t.Context(), task.Task{ID: id}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	const n = 100
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			_, err := store.Update(t.Context(), id, func(tk *task.Task) error {
				tk.Title += "x"
				return nil
			})
			if err != nil {
				t.Errorf("Update: %v", err)
			}
		})
	}
	wg.Wait()

	got, err := store.Get(t.Context(), id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if want := strings.Repeat("x", n); got.Title != want {
		t.Errorf("Title has %d characters, want %d", len(got.Title), n)
	}
}

func TestMemoryStoreCreateDuplicate(t *testing.T) {
	store := task.NewMemoryStore()
	tk := task.Task{ID: uuid.NewV7()}

	if err := store.Create(t.Context(), tk); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := store.Create(t.Context(), tk); err == nil {
		t.Error("Create with duplicate ID succeeded, want error")
	}
}
