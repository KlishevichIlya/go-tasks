package httpapi

import (
	"fmt"
	"log/slog"
	"task-manager/api-gateway/internal/client"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const maxTitleLen = 40

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TaskResponse struct {
	ID          uuid.UUID     `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Status      client.Status `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
	Field string `json:"field,omitempty"`
}

func mapToTaskResponse(t client.Task) TaskResponse {
	return TaskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		CreatedAt:   t.CreatedAt,
	}
}

func (req CreateTaskRequest) validate() error {
	titleLen := utf8.RuneCountInString(req.Title)
	if titleLen > maxTitleLen {
		slog.Info("create model title is too long", "req.Title", titleLen)
		str := fmt.Sprintf("title should be less than %d symbols", maxTitleLen)
		return &client.ValidationError{Field: "title", Message: str}
	}
	if titleLen < 1 {
		slog.Info("create model title shouldn't be empty", "req.Title", titleLen)
		return &client.ValidationError{Field: "title", Message: "must not be empty"}
	}

	return nil
}
