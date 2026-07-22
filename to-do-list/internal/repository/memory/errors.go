package memory

import (
	"fmt"
	"to-do-list/internal/model"

	"github.com/google/uuid"
)

type ErrUserNotFound struct {
	Id uuid.UUID
}

func (e *ErrUserNotFound) Error() string {
	return fmt.Sprintf("There is not any user with Id: %s", e.Id.String())
}

func (e *ErrUserNotFound) Unwrap() error {
	return model.ErrNotFound
}

type ErrTodoAlreadyExists struct {
	Id uuid.UUID
}

func (e *ErrTodoAlreadyExists) Error() string {
	return fmt.Sprintf("Todo with Id: %s already exists", e.Id.String())
}

func (e *ErrTodoAlreadyExists) Unwrap() error {
	return model.ErrAlreadyExist
}
