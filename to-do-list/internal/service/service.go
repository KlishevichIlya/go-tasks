package service

import (
	"to-do-list/internal/model"

	"github.com/google/uuid"
)

type TodoRepository interface {
	GetAll() ([]model.Todo, error)
	GetById(id uuid.UUID) (model.Todo, error)
	Create(t model.Todo) error
	Update(t model.Todo) error
	Delete(id uuid.UUID) error
}

type TodoService struct {
	repo TodoRepository
}

func NewTodoService(repo TodoRepository) *TodoService {
	return &TodoService{
		repo: repo,
	}
}

func (s *TodoService) Create(title string, isCompleted bool) (model.Todo, error) {
	m, err := model.NewTodo(title, isCompleted)
	if err != nil {
		return model.Todo{}, err
	}

	if err := s.repo.Create(*m); err != nil {
		return model.Todo{}, err
	}
	return *m, nil
}

func (s *TodoService) GetAll() ([]model.Todo, error) {
	l, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (s *TodoService) GetById(id uuid.UUID) (model.Todo, error) {
	m, err := s.repo.GetById(id)
	if err != nil {
		return model.Todo{}, err
	}
	return m, nil
}

func (s *TodoService) Update(id uuid.UUID, title string, isCompleted bool) error {
	m, err := s.repo.GetById(id)
	if err != nil {
		return err
	}
	if err := m.SetTitle(title); err != nil {
		return err
	}
	m.SetIsCompleted(isCompleted)
	return s.repo.Update(m)
}

func (s *TodoService) Delete(id uuid.UUID) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	return nil
}
