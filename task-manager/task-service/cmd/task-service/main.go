package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	taskv1 "task-manager/proto/task/v1"
	"task-manager/task-service/internal/grpcserver"
	"task-manager/task-service/internal/repository"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	server := grpc.NewServer()
	dsn := os.Getenv("DATABASE_URL")

	ctxTimeout, cancelConnect := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelConnect()

	pool, err := pgxpool.New(ctxTimeout, dsn)
	if err != nil {
		slog.Error("pool create", "error", err)
		return
	}
	defer pool.Close()
	if err := pool.Ping(ctxTimeout); err != nil {
		slog.Error("pool ping", "error", err)
		return
	}

	taskRepository := repository.NewTaskRepository(pool)
	taskServer := grpcserver.NewServer(taskRepository)
	taskv1.RegisterTaskServiceServer(server, taskServer)
	serverErr := make(chan error, 1)
	go func() {
		listener, err := net.Listen("tcp", ":50051")
		if err != nil {
			serverErr <- err
			return
		}
		if err := server.Serve(listener); err != nil {
			serverErr <- err
		}
	}()
	select {
	case <-ctx.Done():
	case err := <-serverErr:
		slog.Error("grpc serve error", "error", err)
		return
	}

	shutDownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	doneStop := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(doneStop)
	}()

	select {
	case <-doneStop:
	case <-shutDownCtx.Done():
		server.Stop()
	}
}
