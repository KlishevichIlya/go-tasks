package dto

import (
	"time"
	"to-do-list/internal/model"

	"github.com/google/uuid"
)

type TodoResponse struct {
	Id          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	IsCompleted bool      `json:"is_completed"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToResponse(t model.Todo) TodoResponse {
	return TodoResponse{
		Id:          t.Id(),
		Title:       t.Title(),
		IsCompleted: t.IsCompleted(),
		CreatedAt:   t.CreatedAt(),
	}
}
