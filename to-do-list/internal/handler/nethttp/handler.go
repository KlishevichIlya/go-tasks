package nethttp

import (
	"encoding/json"
	"errors"
	"net/http"
	"to-do-list/internal/handler/dto"
	"to-do-list/internal/model"

	"github.com/google/uuid"
)

type TodoService interface {
	GetAll() ([]model.Todo, error)
	GetById(id uuid.UUID) (model.Todo, error)
	Create(title string, isCompleted bool) (model.Todo, error)
	Update(id uuid.UUID, title string, isCompleted bool) error
	Delete(id uuid.UUID) error
}

type TodoHandler struct {
	s TodoService
}

func NewTodoHandler(s TodoService) *TodoHandler {
	return &TodoHandler{
		s: s,
	}
}

func (h *TodoHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", h.getAll)
	mux.HandleFunc("POST /todos", h.create)
	mux.HandleFunc("GET /todos/{id}", h.getById)
	mux.HandleFunc("PUT /todos/{id}", h.update)
	mux.HandleFunc("DELETE /todos/{id}", h.delete)
}

func (h *TodoHandler) getAll(w http.ResponseWriter, r *http.Request) {
	list, err := h.s.GetAll()
	if err != nil {
		writeError(w, err)
		return
	}
	res := make([]dto.TodoResponse, 0, len(list))
	for _, el := range list {
		res = append(res, dto.ToResponse(el))
	}
	writeJson(w, http.StatusOK, res)
}

func (h *TodoHandler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.TodoCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	m, err := h.s.Create(req.Title, req.IsCompleted)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJson(w, http.StatusCreated, dto.ToResponse(m))
}

func (h *TodoHandler) getById(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	m, err := h.s.GetById(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJson(w, http.StatusOK, dto.ToResponse(m))
}

func (h *TodoHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req dto.TodoUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.s.Update(id, req.Title, req.IsCompleted); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *TodoHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.s.Delete(id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, model.ErrAlreadyExist):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, model.ErrTitleRequired):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func writeJson(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
