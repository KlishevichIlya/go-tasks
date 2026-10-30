package client

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

var ErrServiceUnavailable error = errors.New("service is unavailable")
var ErrInvalidInput error = errors.New("invalid input")
var ErrNotFound error = errors.New("not found")

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusBlocked    Status = "blocked"
	StatusDone       Status = "done"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusTodo, StatusBlocked, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
