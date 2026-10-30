package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type InMemoryClient struct {
	hmap map[uuid.UUID]Task
	m    sync.RWMutex
}

func NewInMemoryClient() *InMemoryClient {
	return &InMemoryClient{
		hmap: make(map[uuid.UUID]Task),
	}
}

func (c *InMemoryClient) CreateTask(ctx context.Context, req CreateTaskInput) (Task, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Task{}, fmt.Errorf("generate task id: %w", err)
	}
	t := time.Now().UTC()
	task := Task{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Status:      StatusTodo,
		CreatedAt:   t,
		UpdatedAt:   t,
	}
	c.m.Lock()
	c.hmap[id] = task
	c.m.Unlock()
	return task, nil
}
