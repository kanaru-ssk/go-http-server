package task

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/kanaru-ssk/go-http-server/domain/task"
	"github.com/kanaru-ssk/go-http-server/lib/tx"
)

func NewRepository(
	tasks map[string]*task.Task,
) task.Repository {
	return &repository{
		tasks: tasks,
	}
}

// repository は保存済みデータと呼び出し側でポインタを共有しないよう、
// 読み書きのどちらでも Task を複製して扱う。
type repository struct {
	tasks map[string]*task.Task
}

func (r *repository) Get(ctx context.Context, _ tx.Tx, id string) (*task.Task, error) {
	t, ok := r.tasks[id]
	if !ok || t == nil {
		return nil, fmt.Errorf("task.repository.Get: %w", task.ErrNotFound)
	}

	return cloneTask(t), nil
}

// List は CreatedAt の昇順（同時刻の場合は ID の昇順）で返す。
func (r *repository) List(ctx context.Context, _ tx.Tx) ([]*task.Task, error) {
	list := make([]*task.Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		if t == nil {
			continue
		}
		list = append(list, cloneTask(t))
	}

	slices.SortFunc(list, func(a, b *task.Task) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), strings.Compare(a.ID, b.ID))
	})

	return list, nil
}

func (r *repository) Create(ctx context.Context, _ tx.Tx, t *task.Task) error {
	if r.tasks == nil {
		r.tasks = make(map[string]*task.Task)
	}
	if cur, ok := r.tasks[t.ID]; ok && cur != nil {
		return fmt.Errorf("task.repository.Create: %w", task.ErrAlreadyExists)
	}
	r.tasks[t.ID] = cloneTask(t)

	return nil
}

func (r *repository) Update(ctx context.Context, _ tx.Tx, t *task.Task) error {
	cur, ok := r.tasks[t.ID]
	if !ok || cur == nil {
		return fmt.Errorf("task.repository.Update: %w", task.ErrNotFound)
	}
	r.tasks[t.ID] = cloneTask(t)

	return nil
}

func (r *repository) Delete(ctx context.Context, _ tx.Tx, id string) error {
	cur, ok := r.tasks[id]
	if !ok || cur == nil {
		return fmt.Errorf("task.repository.Delete: %w", task.ErrNotFound)
	}

	delete(r.tasks, id)

	return nil
}

func cloneTask(t *task.Task) *task.Task {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}
