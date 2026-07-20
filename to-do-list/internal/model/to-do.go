package model

import (
	"time"

	"github.com/google/uuid"
)

type Todo struct {
	id          uuid.UUID
	title       string
	isCompleted bool
	createdAt   time.Time
}

func NewTodo(title string, isCompleted bool) (*Todo, error) {
	if title == "" {
		return nil, ErrTitleRequired
	}

	return &Todo{
		id:          uuid.New(),
		title:       title,
		isCompleted: isCompleted,
		createdAt:   time.Now(),
	}, nil
}

func (t *Todo) Id() uuid.UUID {
	return t.id
}

func (t *Todo) Title() string {
	return t.title
}

func (t *Todo) IsCompleted() bool {
	return t.isCompleted
}

func (t *Todo) CreatedAt() time.Time {
	return t.createdAt
}

func (t *Todo) SetTitle(title string) error {
	if title == "" {
		return ErrTitleRequired
	}
	t.title = title
	return nil
}

func (t *Todo) SetIsCompleted(isCompleted bool) {
	t.isCompleted = isCompleted
}
