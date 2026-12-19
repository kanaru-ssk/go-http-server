package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/kanaru-ssk/go-http-server/domain/task"
	"github.com/kanaru-ssk/go-http-server/infrastructure/memory"
	memorytask "github.com/kanaru-ssk/go-http-server/infrastructure/memory/task"
	"github.com/kanaru-ssk/go-http-server/interface/http/handler"
	"github.com/kanaru-ssk/go-http-server/interface/http/middleware"
	"github.com/kanaru-ssk/go-http-server/lib/id"
	"github.com/kanaru-ssk/go-http-server/lib/tx"
	"github.com/kanaru-ssk/go-http-server/usecase"
)

// maxRequestBodyBytes はリクエストボディの最大サイズ
const maxRequestBodyBytes = 1 << 20 // 1 MiB

func main() {
	os.Exit(run())
}

// run は HTTP サーバーを起動し、終了時のプロセスの終了コードを返す。
func run() int {
	// OSシグナルに反応してHTTPサーバーをGraceful Shutdownさせるコンテキストを用意
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	idGenerator := &id.SecureGenerator{}
	mu := &sync.RWMutex{}
	txManager := memory.NewTxManager(mu)
	tasks := make(map[string]*task.Task)
	app := dependencyInjection(idGenerator, txManager, tasks)

	addr := ":8000"
	srv := &http.Server{
		Addr:              addr,
		Handler:           app.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.InfoContext(ctx, "main.run: starting http server", "addr", addr)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		// ListenAndServe は Shutdown を呼ぶまでは常にエラーで終了する（ポートの使用中など）
		slog.ErrorContext(ctx, "main.run: http.Server.ListenAndServe", "err", err)
		return 1
	case <-ctx.Done():
		slog.InfoContext(context.Background(), "main.run: shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.ErrorContext(context.Background(), "main.run: http.Server.Shutdown", "err", err)
		return 1
	}

	return 0
}

type Application struct {
	Handler http.Handler
}

func dependencyInjection(idGenerator id.Generator, txManager tx.Manager, tasks map[string]*task.Task) Application {
	// infrastructure
	taskRepository := memorytask.NewRepository(tasks)

	// domain
	taskFactory := task.NewFactory(idGenerator)

	// usecase
	taskUseCase := usecase.NewTaskUseCase(txManager, taskFactory, taskRepository)

	// interface
	taskHandler := handler.NewTaskHandler(taskUseCase)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handler.HandleGetHealthz)

	mux.HandleFunc("POST /core/v1/task/get", taskHandler.HandleGetV1)
	mux.HandleFunc("POST /core/v1/task/list", taskHandler.HandleListV1)
	mux.HandleFunc("POST /core/v1/task/create", taskHandler.HandleCreateV1)
	mux.HandleFunc("POST /core/v1/task/update", taskHandler.HandleUpdateV1)
	mux.HandleFunc("POST /core/v1/task/delete", taskHandler.HandleDeleteV1)
	mux.HandleFunc("POST /core/v1/task/done", taskHandler.HandleDoneV1)

	return Application{
		Handler: middleware.MaxBytes(middleware.JSONFallback(mux), maxRequestBodyBytes),
	}
}
