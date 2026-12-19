package task

import (
	"context"
	"time"
	"uuid"
)

// Store はタスクの永続化を抽象化する。
//
// 実装は複数のゴルーチンから同時に呼び出されても安全でなければならない。
// データベースなどに差し替える場合は、このインターフェースを実装する。
type Store interface {
	// Create は新しいタスクを保存する。
	Create(ctx context.Context, t Task) error

	// Get は id に一致するタスクを返す。存在しない場合は ErrNotFound を返す。
	Get(ctx context.Context, id uuid.UUID) (Task, error)

	// List はすべてのタスクを作成日時の昇順で返す。
	List(ctx context.Context) ([]Task, error)

	// Update は id に一致するタスクに fn を適用して保存し、更新後のタスクを返す。
	// 読み取りから保存までをアトミックに行う。
	// 存在しない場合は ErrNotFound を、fn がエラーを返した場合はそのエラーを返し、何も保存しない。
	Update(ctx context.Context, id uuid.UUID, fn func(*Task) error) (Task, error)

	// Delete は id に一致するタスクを削除する。存在しない場合は ErrNotFound を返す。
	Delete(ctx context.Context, id uuid.UUID) error
}

// Service はタスクに関するユースケースを提供する。
// HTTP 以外の入口 (CLI や gRPC など) からも同じように利用できる。
type Service struct {
	store Store
}

// NewService は store を使う Service を返す。
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Create は新しいタスクを作成する。
func (s *Service) Create(ctx context.Context, title string) (Task, error) {
	t, err := newTask(title, time.Now())
	if err != nil {
		return Task{}, err
	}
	if err := s.store.Create(ctx, t); err != nil {
		return Task{}, err
	}
	return t, nil
}

// Get は id に一致するタスクを返す。
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Task, error) {
	return s.store.Get(ctx, id)
}

// List はすべてのタスクを作成日時の昇順で返す。
func (s *Service) List(ctx context.Context) ([]Task, error) {
	return s.store.List(ctx)
}

// Update は id に一致するタスクを p の内容で部分更新する。
func (s *Service) Update(ctx context.Context, id uuid.UUID, p Patch) (Task, error) {
	return s.store.Update(ctx, id, func(t *Task) error {
		return t.apply(p, time.Now())
	})
}

// Delete は id に一致するタスクを削除する。
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}
