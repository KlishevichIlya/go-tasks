package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"task-manager/api-gateway/internal/client"

	"github.com/google/uuid"
)

type TaskService interface {
	CreateTask(ctx context.Context, req client.CreateTaskInput) (client.Task, error)
	GetTaskByID(ctx context.Context, id uuid.UUID) (client.Task, error)
}

type Handler struct {
	taskService TaskService
}

func NewHandler(ts TaskService) *Handler {
	return &Handler{
		taskService: ts,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]string{}
	response["status"] = "ok"
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Info("decode create model error", "error", err)
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	err := req.validate()
	if err != nil {
		handleServiceError(w, err)
		return
	}

	task, err := h.taskService.CreateTask(r.Context(), client.CreateTaskInput(req))
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, mapToTaskResponse(task))
}

func (h *Handler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		slog.Info("get task", "error", err)
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	task, err := h.taskService.GetTaskByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapToTaskResponse(task))
}

func writeJSON(w http.ResponseWriter, status int, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

func handleServiceError(w http.ResponseWriter, err error) {
	var e *client.ValidationError
	switch {
	case errors.As(err, &e):
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: e.Message, Field: e.Field})
	case errors.Is(err, client.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, client.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, client.ErrServiceUnavailable):
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
	default:
		slog.Error("internal server error", "error", err)
		writeError(w, http.StatusInternalServerError, "internal service error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
