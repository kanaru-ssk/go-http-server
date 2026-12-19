package httpapi_test

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kanaru-ssk/go-http-server/internal/httpapi"
	"github.com/kanaru-ssk/go-http-server/internal/model/task"
)

// newHandler はテスト用のハンドラを返す。ログはテストの出力に書き込まれる。
func newHandler(t *testing.T) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(t.Output(), nil))
	return httpapi.NewHandler(logger, task.NewService(task.NewMemoryStore()))
}

// serve は h にリクエストを送り、レスポンスを返す。
func serve(t *testing.T, h http.Handler, method, target, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

// decode はレスポンスボディを T としてデコードする。
func decode[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	var v T
	if err := json.UnmarshalRead(res.Body, &v); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return v
}

type taskBody struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type problemBody struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func TestHealthz(t *testing.T) {
	res := serve(t, newHandler(t), "GET", "/healthz", "")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	if got := decode[map[string]string](t, res); got["status"] != "ok" {
		t.Errorf("body = %v, want status ok", got)
	}
}

// TestTaskLifecycle は作成から削除までの一連の操作を API 経由で確認する。
func TestTaskLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHandler(t)
		start := time.Now()

		// 作成
		res := serve(t, h, "POST", "/tasks", `{"title":"write docs"}`)
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("POST /tasks: status = %d, want %d", res.StatusCode, http.StatusCreated)
		}
		if got := res.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		created := decode[taskBody](t, res)
		want := taskBody{ID: created.ID, Title: "write docs", Status: "todo", CreatedAt: start, UpdatedAt: start}
		if !equalTask(created, want) {
			t.Errorf("POST /tasks: body = %+v, want %+v", created, want)
		}
		location := "/tasks/" + created.ID
		if got := res.Header.Get("Location"); got != location {
			t.Errorf("Location = %q, want %q", got, location)
		}

		// 取得
		res = serve(t, h, "GET", location, "")
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want %d", location, res.StatusCode, http.StatusOK)
		}
		if got := decode[taskBody](t, res); !equalTask(got, want) {
			t.Errorf("GET %s: body = %+v, want %+v", location, got, want)
		}

		// 一覧
		res = serve(t, h, "GET", "/tasks", "")
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET /tasks: status = %d, want %d", res.StatusCode, http.StatusOK)
		}
		list := decode[struct {
			Tasks []taskBody `json:"tasks"`
		}](t, res)
		if len(list.Tasks) != 1 || !equalTask(list.Tasks[0], want) {
			t.Errorf("GET /tasks: tasks = %+v, want [%+v]", list.Tasks, want)
		}

		// 部分更新
		time.Sleep(time.Minute)
		res = serve(t, h, "PATCH", location, `{"status":"done"}`)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("PATCH %s: status = %d, want %d", location, res.StatusCode, http.StatusOK)
		}
		want.Status = "done"
		want.UpdatedAt = start.Add(time.Minute)
		if got := decode[taskBody](t, res); !equalTask(got, want) {
			t.Errorf("PATCH %s: body = %+v, want %+v", location, got, want)
		}

		// 削除
		res = serve(t, h, "DELETE", location, "")
		if res.StatusCode != http.StatusNoContent {
			t.Fatalf("DELETE %s: status = %d, want %d", location, res.StatusCode, http.StatusNoContent)
		}
		res = serve(t, h, "GET", location, "")
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s after DELETE: status = %d, want %d", location, res.StatusCode, http.StatusNotFound)
		}
	})
}

func TestListTasksEmpty(t *testing.T) {
	res := serve(t, newHandler(t), "GET", "/tasks", "")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	body := decode[map[string][]taskBody](t, res)
	if tasks, ok := body["tasks"]; !ok || tasks == nil || len(tasks) != 0 {
		t.Errorf("body = %v, want {\"tasks\":[]}", body)
	}
}

// TestErrors はエラー時に適切なステータスコードと Problem Details が返ることを確認する。
func TestErrors(t *testing.T) {
	h := newHandler(t)
	res := serve(t, h, "POST", "/tasks", `{"title":"existing"}`)
	existing := "/tasks/" + decode[taskBody](t, res).ID

	const unknownID = "/tasks/0198c3b5-8f4e-7c31-9c5e-6f1a2b3c4d5e"
	tests := []struct {
		name   string
		method string
		target string
		body   string
		status int
		detail string // 空の場合は detail が空でないことだけを確認する
	}{
		{"empty body", "POST", "/tasks", "", http.StatusBadRequest, ""},
		{"malformed JSON", "POST", "/tasks", `{"title":`, http.StatusBadRequest, ""},
		{"duplicate field", "POST", "/tasks", `{"title":"a","title":"b"}`, http.StatusBadRequest, ""},
		{"trailing data", "POST", "/tasks", `{"title":"a"} {}`, http.StatusBadRequest, ""},
		{"not an object", "POST", "/tasks", `[]`, http.StatusBadRequest, "request body must be a JSON object"},
		{"wrong type", "POST", "/tasks", `{"title":1}`, http.StatusBadRequest, `invalid value for field "/title"`},
		{"unknown field", "POST", "/tasks", `{"title":"a","done":true}`, http.StatusBadRequest, `unknown field "/done"`},
		{"too large body", "POST", "/tasks", `{"title":"` + strings.Repeat("a", 1<<20) + `"}`, http.StatusRequestEntityTooLarge, "request body must be at most 1048576 bytes"},
		{"empty title", "POST", "/tasks", `{"title":"  "}`, http.StatusUnprocessableEntity, "invalid task: title must not be empty"},
		{"invalid status", "PATCH", existing, `{"status":"doing"}`, http.StatusUnprocessableEntity, `invalid task: status must be "todo" or "done"`},
		{"unknown id", "GET", unknownID, "", http.StatusNotFound, "task not found"},
		{"malformed id", "GET", "/tasks/not-a-uuid", "", http.StatusNotFound, "task not found"},
		{"update unknown id", "PATCH", unknownID, `{"title":"a"}`, http.StatusNotFound, "task not found"},
		{"delete unknown id", "DELETE", unknownID, "", http.StatusNotFound, "task not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := serve(t, h, tt.method, tt.target, tt.body)

			if res.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.status)
			}
			if got := res.Header.Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q, want application/problem+json", got)
			}
			got := decode[problemBody](t, res)
			want := problemBody{Type: "about:blank", Title: http.StatusText(tt.status), Status: tt.status, Detail: tt.detail}
			if tt.detail == "" {
				if got.Detail == "" {
					t.Error("detail is empty")
				}
				want.Detail = got.Detail
			}
			if got != want {
				t.Errorf("body = %+v, want %+v", got, want)
			}
		})
	}
}

// ServeMux はメソッドが一致しないリクエストに 405 と Allow ヘッダーを返す。
func TestMethodNotAllowed(t *testing.T) {
	res := serve(t, newHandler(t), "PUT", "/tasks", "")

	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusMethodNotAllowed)
	}
	if got := res.Header.Get("Allow"); got == "" {
		t.Error("Allow header is empty")
	}
}

func equalTask(a, b taskBody) bool {
	return a.ID == b.ID && a.Title == b.Title && a.Status == b.Status &&
		a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt)
}
