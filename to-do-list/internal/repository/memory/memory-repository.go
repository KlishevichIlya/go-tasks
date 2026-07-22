package memory

import (
	"sync"
	"to-do-list/internal/model"

	"github.com/google/uuid"
)

type MemoryRepository struct {
	data map[uuid.UUID]model.Todo
	rw   sync.RWMutex
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		data: make(map[uuid.UUID]model.Todo),
	}
}

func (r *MemoryRepository) GetAll() ([]model.Todo, error) {
	r.rw.RLock()
	defer r.rw.RUnlock()

	res := make([]model.Todo, 0, len(r.data))
	for _, el := range r.data {
		res = append(res, el)
	}
	return res, nil
}

func (r *MemoryRepository) GetById(id uuid.UUID) (model.Todo, error) {
	r.rw.RLock()
	defer r.rw.RUnlock()

	el, ok := r.data[id]
	if !ok {
		return model.Todo{}, &ErrUserNotFound{
			Id: id,
		}
	}

	return el, nil
}

func (r *MemoryRepository) Create(t model.Todo) error {
	r.rw.Lock()
	defer r.rw.Unlock()
	id := t.Id()

	_, ok := r.data[id]
	if ok {
		return &ErrTodoAlreadyExists{Id: id}
	}

	r.data[id] = t
	return nil
}

func (r *MemoryRepository) Update(t model.Todo) error {
	r.rw.Lock()
	defer r.rw.Unlock()
	id := t.Id()

	_, ok := r.data[id]
	if !ok {
		return &ErrUserNotFound{
			Id: id,
		}
	}
	r.data[id] = t
	return nil
}

func (r *MemoryRepository) Delete(id uuid.UUID) error {
	r.rw.Lock()
	defer r.rw.Unlock()

	_, ok := r.data[id]
	if !ok {
		return &ErrUserNotFound{
			Id: id,
		}
	}
	delete(r.data, id)
	return nil
}
