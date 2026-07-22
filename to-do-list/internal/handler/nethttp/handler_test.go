package nethttp

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"to-do-list/internal/model"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGetAll_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	s := NewMockTodoService(ctrl)

	m, _ := model.NewTodo("title", false)
	s.EXPECT().GetAll().Return([]model.Todo{*m}, nil)

	h := NewTodoHandler(s)

	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	w := httptest.NewRecorder()

	h.getAll(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "title")
}
