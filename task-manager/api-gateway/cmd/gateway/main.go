package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"task-manager/api-gateway/internal/client"
	"task-manager/api-gateway/internal/httpapi"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	//taskClient := client.NewInMemoryClient()
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("grpcclient initialize error", "error", err)
		return
	}
	defer conn.Close()
	grpcClient := client.NewGRPCClient(conn)
	handler := httpapi.NewHandler(grpcClient)
	mux := httpapi.NewServeMux(handler)

	server := http.Server{
		Addr:              ":9393",
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       30 * time.Second,
		WriteTimeout:      15 * time.Second,
		Handler:           mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("started listening on port %s", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Printf("received signal for stop")
	case err := <-errCh:
		log.Printf("received listening error : %v", err)
		return
	}

	shutDownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutDownCtx); err != nil {
		log.Printf("shutdown server error:%v", err)
		return
	}

	log.Printf("server stopped")
}
