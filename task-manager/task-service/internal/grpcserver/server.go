package grpcserver

import (
	"context"
	"errors"
	"log/slog"
	taskv1 "task-manager/proto/task/v1"
	"task-manager/task-service/internal/domain"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	taskv1.UnimplementedTaskServiceServer
	taskRepository TaskRepository
}

type TaskRepository interface {
	Create(ctx context.Context, title, description string) (domain.Task, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Task, error)
}

func NewServer(tr TaskRepository) *Server {
	return &Server{
		taskRepository: tr,
	}
}

func (s *Server) CreateTask(ctx context.Context, req *taskv1.CreateTaskRequest) (*taskv1.CreateTaskResponse, error) {
	task, err := s.taskRepository.Create(ctx, req.GetTitle(), req.GetDescription())
	if err != nil {
		slog.Error("create task", "error", err)
		return nil, status.Error(codes.Internal, "create task")
	}
	return &taskv1.CreateTaskResponse{Task: toProtoTask(task)}, nil
}

func (s *Server) GetTask(ctx context.Context, req *taskv1.GetTaskRequest) (*taskv1.GetTaskResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "id is not uuid")
	}
	task, err := s.taskRepository.Get(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found task")
		}
		slog.Error("get task", "error", err)
		return nil, status.Error(codes.Internal, "get task")
	}
	return &taskv1.GetTaskResponse{Task: toProtoTask(task)}, nil
}

func toProtoTask(t domain.Task) *taskv1.Task {
	return &taskv1.Task{
		Id:          t.ID.String(),
		Title:       t.Title,
		Description: t.Description,
		Status:      toProtoStatus(t.Status),
		CreatedAt:   timestamppb.New(t.CreatedAt),
		UpdatedAt:   timestamppb.New(t.UpdatedAt),
	}
}

func toProtoStatus(s domain.Status) taskv1.TaskStatus {
	switch s {
	case domain.StatusTodo:
		return taskv1.TaskStatus_TASK_STATUS_TODO
	case domain.StatusInProgress:
		return taskv1.TaskStatus_TASK_STATUS_IN_PROGRESS
	case domain.StatusBlocked:
		return taskv1.TaskStatus_TASK_STATUS_BLOCKED
	case domain.StatusDone:
		return taskv1.TaskStatus_TASK_STATUS_DONE
	default:
		return taskv1.TaskStatus_TASK_STATUS_UNSPECIFIED
	}
}
