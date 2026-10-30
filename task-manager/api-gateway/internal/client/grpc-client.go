package client

import (
	"context"
	"fmt"
	taskv1 "task-manager/proto/task/v1"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCClient struct {
	taskService taskv1.TaskServiceClient
}

func NewGRPCClient(conn *grpc.ClientConn) *GRPCClient {
	return &GRPCClient{
		taskService: taskv1.NewTaskServiceClient(conn),
	}
}

func (c *GRPCClient) CreateTask(ctx context.Context, req CreateTaskInput) (Task, error) {
	r := &taskv1.CreateTaskRequest{
		Title:       req.Title,
		Description: req.Description,
	}
	resp, err := c.taskService.CreateTask(ctx, r)
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", convertErrors(err))
	}
	task, err := fromProtoToTask(resp.GetTask())
	if err != nil {
		return Task{}, fmt.Errorf("map response: %w", err)
	}
	return task, nil
}

func (c *GRPCClient) GetTaskByID(ctx context.Context, id uuid.UUID) (Task, error) {
	req := &taskv1.GetTaskRequest{
		Id: id.String(),
	}

	var resp *taskv1.GetTaskResponse
	ctxTimeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	err := retry(ctxTimeout, func() error {
		var err error
		resp, err = c.taskService.GetTask(ctxTimeout, req)
		return err
	})
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", convertErrors(err))
	}

	task, err := fromProtoToTask(resp.GetTask())
	if err != nil {
		return Task{}, fmt.Errorf("map response: %w", err)
	}

	return task, nil
}

func fromProtoToTask(resp *taskv1.Task) (Task, error) {
	taskId, err := uuid.Parse(resp.GetId())
	if err != nil {
		return Task{}, fmt.Errorf("parse id: %w", err)
	}
	taskStatus, err := convertStatus(resp.GetStatus())
	if err != nil {
		return Task{}, fmt.Errorf("convert status: %w", err)
	}
	t := Task{
		ID:          taskId,
		Title:       resp.GetTitle(),
		Description: resp.GetDescription(),
		Status:      taskStatus,
		CreatedAt:   resp.GetCreatedAt().AsTime(),
		UpdatedAt:   resp.GetUpdatedAt().AsTime(),
	}
	return t, nil
}

func convertStatus(s taskv1.TaskStatus) (Status, error) {
	switch s {
	case taskv1.TaskStatus_TASK_STATUS_TODO:
		return StatusTodo, nil
	case taskv1.TaskStatus_TASK_STATUS_BLOCKED:
		return StatusBlocked, nil
	case taskv1.TaskStatus_TASK_STATUS_IN_PROGRESS:
		return StatusInProgress, nil
	case taskv1.TaskStatus_TASK_STATUS_DONE:
		return StatusDone, nil
	default:
		return "", fmt.Errorf("unknown task status: %v", s)
	}
}

func convertErrors(e error) error {
	switch status.Code(e) {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidInput, status.Convert(e).Message())
	case codes.Unavailable:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(e).Message())
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrNotFound, status.Convert(e).Message())
	default:
		return e
	}
}
