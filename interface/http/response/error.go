package response

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
)

type ErrorCode string

const (
	// 4xx errors
	ErrInvalidRequestBody  ErrorCode = "INVALID_REQUEST_BODY"
	ErrRequestBodyTooLarge ErrorCode = "REQUEST_BODY_TOO_LARGE"
	ErrMethodNotAllowed    ErrorCode = "METHOD_NOT_ALLOWED"
	ErrNotFound            ErrorCode = "NOT_FOUND"

	// 5xx errors
	ErrInternalServerError ErrorCode = "INTERNAL_SERVER_ERROR"
)

type ErrorJson struct {
	ErrorCode ErrorCode `json:"errorCode"`
}

type ErrResMap struct {
	Err        error
	StatusCode int
	ErrorCode  ErrorCode
}

// RenderError は err に対応するエラーレスポンスを maps から探して返す。
// maps のどれにも該当しない場合は 500 を返す。
// ログは 4xx を Warn、5xx を Error で出力する。
func RenderError(ctx context.Context, w http.ResponseWriter, op string, err error, maps []ErrResMap) {
	statusCode, errorCode := http.StatusInternalServerError, ErrInternalServerError
	for _, m := range maps {
		if errors.Is(err, m.Err) {
			statusCode, errorCode = m.StatusCode, m.ErrorCode
			break
		}
	}

	level := slog.LevelWarn
	if statusCode >= http.StatusInternalServerError {
		level = slog.LevelError
	}
	slog.Log(ctx, level, op, "statusCode", statusCode, "err", err)

	RenderJson(ctx, w, statusCode, ErrorJson{ErrorCode: errorCode})
}

// RenderDecodeError はリクエストボディのデコードエラーを返す。
// ボディが上限サイズを超えた場合は 413、それ以外は 400 を返す。
func RenderDecodeError(ctx context.Context, w http.ResponseWriter, op string, err error) {
	statusCode, errorCode := http.StatusBadRequest, ErrInvalidRequestBody
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		statusCode, errorCode = http.StatusRequestEntityTooLarge, ErrRequestBodyTooLarge
	}

	slog.WarnContext(ctx, op+": request json decode error", "statusCode", statusCode, "err", err)
	RenderJson(ctx, w, statusCode, ErrorJson{ErrorCode: errorCode})
}
