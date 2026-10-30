package repository

import (
	"context"
	"errors"
	"fmt"
	"task-manager/task-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(p *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		pool: p,
	}
}

func (tr *TaskRepository) Create(ctx context.Context, title, description string) (domain.Task, error) {
	sql := "INSERT INTO tasks (title, description) VALUES ($1, $2) RETURNING id, status, created_at, updated_at;"
	row := tr.pool.QueryRow(ctx, sql, title, description)
	t := domain.Task{
		Title:       title,
		Description: description,
	}
	err := row.Scan(&t.ID, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return domain.Task{}, fmt.Errorf("task create: %w", err)
	}
	return t, nil
}

func (tr *TaskRepository) Get(ctx context.Context, id uuid.UUID) (domain.Task, error) {
	sql := "SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE id=$1;"
	rows, err := tr.pool.Query(ctx, sql, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task: %w", err)
	}
	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, domain.ErrNotFound
		}
		return domain.Task{}, fmt.Errorf("map task: %w", err)
	}
	return task, nil
}
