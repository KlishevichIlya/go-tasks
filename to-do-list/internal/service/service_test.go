package service

import (
	"errors"
	"testing"
	"to-do-list/internal/model"

	"github.com/google/uuid"
)

var _ TodoRepository = (*mockRepo)(nil)

type mockRepo struct {
	getAllFn  func() ([]model.Todo, error)
	getByIdFn func(id uuid.UUID) (model.Todo, error)
	createFn  func(t model.Todo) error
	updateFn  func(t model.Todo) error
	deleteFn  func(id uuid.UUID) error
}

func (m *mockRepo) GetAll() ([]model.Todo, error) {
	return m.getAllFn()
}

func (m *mockRepo) Create(t model.Todo) error {
	return m.createFn(t)
}

func (m *mockRepo) GetById(id uuid.UUID) (model.Todo, error) {
	return m.getByIdFn(id)
}

func (m *mockRepo) Update(t model.Todo) error {
	return m.updateFn(t)
}

func (m *mockRepo) Delete(id uuid.UUID) error {
	return m.deleteFn(id)
}

func TestCreateWithTitle(t *testing.T) {
	cases := []struct {
		name      string
		title     string
		repoErr   error
		expectErr error
		isCalled  bool
	}{
		{
			name:      "empty title",
			title:     "",
			expectErr: model.ErrTitleRequired,
			isCalled:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			repo := &mockRepo{
				createFn: func(t model.Todo) error {
					called = true
					return tc.repoErr
				},
			}

			s := NewTodoService(repo)
			_, err := s.Create(tc.title, false)
			if tc.expectErr != nil {
				if !errors.Is(err, tc.expectErr) {
					t.Errorf("err=%v expected =%v", err, tc.expectErr)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if called != tc.isCalled {
				t.Errorf("called = %v, want %v", called, tc.isCalled)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	cases := []struct {
		name           string
		title          string
		isCompleted    bool
		getByIdErr     error
		updateErr      error
		expectedErr    error
		isCalledUpdate bool
	}{
		{
			name:           "not found by id",
			title:          "some title",
			expectedErr:    model.ErrNotFound,
			getByIdErr:     model.ErrNotFound,
			isCalledUpdate: false,
		},
		{
			name:           "empty title",
			title:          "",
			expectedErr:    model.ErrTitleRequired,
			isCalledUpdate: false,
		},
		{
			name:           "success",
			title:          "title",
			expectedErr:    nil,
			getByIdErr:     nil,
			updateErr:      nil,
			isCalledUpdate: true,
		},
		{
			name:           "update error",
			title:          "title",
			expectedErr:    model.ErrNotFound,
			getByIdErr:     nil,
			updateErr:      model.ErrNotFound,
			isCalledUpdate: true,
		},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {
			isCalledUpdate := false
			m, _ := model.NewTodo("title", false)
			repo := &mockRepo{
				getByIdFn: func(id uuid.UUID) (model.Todo, error) {
					if tc.getByIdErr != nil {
						return model.Todo{}, tc.getByIdErr
					}

					return *m, nil
				},
				updateFn: func(t model.Todo) error {
					isCalledUpdate = true
					return tc.updateErr
				},
			}

			srv := NewTodoService(repo)

			err := srv.Update(uuid.Nil, tc.title, tc.isCompleted)
			if tc.expectedErr != nil {
				if !errors.Is(err, tc.expectedErr) {
					t.Errorf("err=%v expected err=%v", err, tc.expectedErr)
				}
			} else if err != nil {
				t.Errorf("unexpected error =%v", err)
			}

			if isCalledUpdate != tc.isCalledUpdate {
				t.Errorf("isCalledUpdate=%v expected isCalledUpdate=%v", isCalledUpdate, tc.isCalledUpdate)
			}
		})
	}
}
