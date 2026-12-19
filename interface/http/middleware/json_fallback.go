package middleware

import (
	"net/http"

	"github.com/kanaru-ssk/go-http-server/interface/http/response"
)

// JSONFallback は mux に一致するルートがない場合（404, 405）に、
// http.ServeMux 標準の text/plain ではなく JSON のエラーレスポンスを返す。
func JSONFallback(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		// ServeMux 標準のハンドラを実行してステータスコードと Allow ヘッダーだけ取り出す
		rec := &statusRecorder{header: http.Header{}, statusCode: http.StatusOK}
		h.ServeHTTP(rec, r)

		ctx := r.Context()
		switch rec.statusCode {
		case http.StatusMethodNotAllowed:
			if allow := rec.header.Get("Allow"); allow != "" {
				w.Header().Set("Allow", allow)
			}
			response.RenderJson(ctx, w, http.StatusMethodNotAllowed, response.ErrorJson{ErrorCode: response.ErrMethodNotAllowed})
		default:
			response.RenderJson(ctx, w, http.StatusNotFound, response.ErrorJson{ErrorCode: response.ErrNotFound})
		}
	})
}

type statusRecorder struct {
	header     http.Header
	statusCode int
}

func (r *statusRecorder) Header() http.Header         { return r.header }
func (r *statusRecorder) Write(b []byte) (int, error) { return len(b), nil }
func (r *statusRecorder) WriteHeader(statusCode int)  { r.statusCode = statusCode }
