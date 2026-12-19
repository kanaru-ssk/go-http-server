package task

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"uuid"
)

// MemoryStore はタスクをメモリ上に保持する [Store] の実装。
// プロセスが終了するとデータは失われる。
type MemoryStore struct {
	mu    sync.RWMutex
	tasks map[uuid.UUID]Task
}

var _ Store = (*MemoryStore)(nil)

// NewMemoryStore は空の MemoryStore を返す。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{tasks: make(map[uuid.UUID]Task)}
}

func (s *MemoryStore) Create(_ context.Context, t Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[t.ID]; ok {
		return fmt.Errorf("task %s already exists", t.ID)
	}
	s.tasks[t.ID] = t
	return nil
}

func (s *MemoryStore) Get(_ context.Context, id uuid.UUID) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) List(_ context.Context) ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	slices.SortFunc(tasks, func(a, b Task) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), a.ID.Compare(b.ID))
	})
	return tasks, nil
}

func (s *MemoryStore) Update(_ context.Context, id uuid.UUID, fn func(*Task) error) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	// t はマップ内の値のコピーなので、fn が失敗しても保存済みのデータは変わらない。
	if err := fn(&t); err != nil {
		return Task{}, err
	}
	s.tasks[id] = t
	return t, nil
}

func (s *MemoryStore) Delete(_ context.Context, id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}
