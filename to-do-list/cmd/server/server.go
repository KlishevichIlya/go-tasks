package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"to-do-list/internal/handler/ginhandler"
	"to-do-list/internal/handler/nethttp"
	"to-do-list/internal/middleware"
	"to-do-list/internal/repository/memory"
	"to-do-list/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	repo := memory.NewMemoryRepository()
	s := service.NewTodoService(repo)
	hn := nethttp.NewTodoHandler(s)
	hg := ginhandler.NewTodoHandler(s)

	mux := http.NewServeMux()
	ginEngine := gin.Default()

	hg.Register(ginEngine)
	hn.Register(mux)

	httpHandler := middleware.Chain(mux,
		middleware.Recovery,
		middleware.Logging,
	)

	srv := http.Server{
		Addr:    ":8080",
		Handler: httpHandler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server error", "err", err)
		}
	}()

	go func() {
		if err := ginEngine.Run(":8081"); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("gin server error", "err", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("forced shutdown", "err", err)
	}
	slog.Info("stopped gracefully")

}
