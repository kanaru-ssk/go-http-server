package middleware

import "net/http"

// MaxBytes はリクエストボディのサイズを n バイトに制限する。
// 上限を超えると Body の読み込みが *http.MaxBytesError を返す。
func MaxBytes(next http.Handler, n int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, n)
		next.ServeHTTP(w, r)
	})
}
