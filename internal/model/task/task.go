// Package task はタスク管理のモデル (データ、ルール、ユースケース、永続化) を提供する。
//
// このパッケージは HTTP やデータベースなどの入出力の詳細に依存しない。
// 永続化は [Store] インターフェースを通して行う。
package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

// MaxTitleLength はタイトルの最大文字数。
const MaxTitleLength = 100

var (
	// ErrNotFound はタスクが存在しないことを表す。
	ErrNotFound = errors.New("task not found")

	// ErrInvalid は入力値がタスクのルールに違反していることを表す。
	// 返されるエラーは ErrInvalid をラップし、違反内容をメッセージに含む。
	ErrInvalid = errors.New("invalid task")
)

// Status はタスクの状態を表す。
type Status string

const (
	StatusTodo Status = "todo"
	StatusDone Status = "done"
)

// Task はタスクを表す。
type Task struct {
	ID        uuid.UUID
	Title     string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Patch はタスクの部分更新の内容を表す。nil のフィールドは変更しない。
type Patch struct {
	Title  *string
	Status *Status
}

// newTask はタイトルを検証して新しいタスクを作成する。
func newTask(title string, now time.Time) (Task, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Task{}, err
	}
	return Task{
		ID:        uuid.NewV7(),
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// apply は p を検証して t に適用する。
// エラーを返した場合、t は途中まで変更されている可能性がある。
func (t *Task) apply(p Patch, now time.Time) error {
	if p.Title != nil {
		title, err := normalizeTitle(*p.Title)
		if err != nil {
			return err
		}
		t.Title = title
	}
	if p.Status != nil {
		if err := validateStatus(*p.Status); err != nil {
			return err
		}
		t.Status = *p.Status
	}
	t.UpdatedAt = now
	return nil
}

// normalizeTitle は前後の空白を取り除いたタイトルを検証して返す。
func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return "", fmt.Errorf("%w: title must not be empty", ErrInvalid)
	case utf8.RuneCountInString(title) > MaxTitleLength:
		return "", fmt.Errorf("%w: title must be at most %d characters", ErrInvalid, MaxTitleLength)
	}
	return title, nil
}

func validateStatus(s Status) error {
	switch s {
	case StatusTodo, StatusDone:
		return nil
	}
	return fmt.Errorf("%w: status must be %q or %q", ErrInvalid, StatusTodo, StatusDone)
}
