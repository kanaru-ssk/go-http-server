package httpapi

import (
	"log/slog"
	"net/http"
	"time"
)

// logRequests はリクエストごとにメソッド、パス、ステータスコード、処理時間をログに出力する。
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		logger.InfoContext(r.Context(), "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)),
		)
	})
}

// statusRecorder はハンドラが書き込んだステータスコードを記録する。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap は元の ResponseWriter を返す。
// http.ResponseController が Flush などの機能を元の ResponseWriter から利用できるようにする。
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
