// Package httpapi は task パッケージの機能を JSON の HTTP API として公開する。
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/kanaru-ssk/go-http-server/internal/model/task"
)

// NewHandler は API のすべてのルートを登録した http.Handler を返す。
//
// エンドポイントの一覧はこの関数だけを見れば分かるようにしている。
func NewHandler(logger *slog.Logger, tasks *task.Service) http.Handler {
	a := &api{logger: logger, tasks: tasks}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.healthz)
	mux.HandleFunc("GET /tasks", a.listTasks)
	mux.HandleFunc("POST /tasks", a.createTask)
	mux.HandleFunc("GET /tasks/{id}", a.getTask)
	mux.HandleFunc("PATCH /tasks/{id}", a.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", a.deleteTask)

	return logRequests(logger, mux)
}

// api はハンドラが共有する依存をまとめる。
type api struct {
	logger *slog.Logger
	tasks  *task.Service
}

// GET /healthz
func (a *api) healthz(w http.ResponseWriter, r *http.Request) {
	a.writeJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}
