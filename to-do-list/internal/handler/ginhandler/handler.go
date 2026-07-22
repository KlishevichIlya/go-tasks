package ginhandler

import (
	"errors"
	"net/http"
	"to-do-list/internal/handler/dto"
	"to-do-list/internal/model"

	"github.com/gin-gonic/gin"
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

func (h *TodoHandler) Register(r *gin.Engine) {
	r.GET("/todos", h.getAll)
	r.POST("/todos", h.create)
	r.GET("/todos/:id", h.getById)
	r.PUT("/todos/:id", h.update)
	r.DELETE("/todos/:id", h.delete)
}

func (h *TodoHandler) getAll(c *gin.Context) {
	list, err := h.s.GetAll()
	if err != nil {
		writeError(c, err)
		return
	}
	res := make([]dto.TodoResponse, 0, len(list))
	for _, el := range list {
		res = append(res, dto.ToResponse(el))
	}
	c.JSON(http.StatusOK, res)
}

func (h *TodoHandler) create(c *gin.Context) {
	var req dto.TodoCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	m, err := h.s.Create(req.Title, req.IsCompleted)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.ToResponse(m))
}

func (h *TodoHandler) getById(c *gin.Context) {

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	m, err := h.s.GetById(id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToResponse(m))
}

func (h *TodoHandler) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.TodoUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := h.s.Update(id, req.Title, req.IsCompleted); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusOK)
}

func (h *TodoHandler) delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.s.Delete(id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusOK)
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, model.ErrAlreadyExist):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, model.ErrTitleRequired):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
