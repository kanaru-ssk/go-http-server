package httpapi

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"

	"github.com/kanaru-ssk/go-http-server/internal/model/task"
)

// maxRequestBodyBytes はリクエストボディの最大サイズ。
const maxRequestBodyBytes = 1 << 20 // 1 MiB

// badRequestError はリクエストボディの形式が不正であることを表す。
// Error が返すメッセージはクライアントにそのまま返しても安全な内容にする。
type badRequestError struct {
	msg string
	err error
}

func (e *badRequestError) Error() string { return e.msg }
func (e *badRequestError) Unwrap() error { return e.err }

// decodeJSON はリクエストボディを JSON として v にデコードする。
//
// ボディのサイズを制限し、未知のフィールドを拒否する。
// encoding/json/v2 は重複したキーや不正な UTF-8、末尾の余分なデータも拒否する。
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	body := http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	if err := json.UnmarshalRead(body, v, json.RejectUnknownMembers(true)); err != nil {
		return &badRequestError{msg: describeJSONError(err), err: err}
	}
	return nil
}

// describeJSONError はデコードエラーをクライアント向けの説明に変換する。
// json.SemanticError のメッセージには Go の型名が含まれるため、そのままは返さない。
func describeJSONError(err error) string {
	serr, ok := errors.AsType[*json.SemanticError](err)
	switch {
	case !ok:
		// 構文エラー (jsontext.SyntacticError) のメッセージは内部の情報を含まない。
		return err.Error()
	case errors.Is(err, json.ErrUnknownName):
		return fmt.Sprintf("unknown field %q", serr.JSONPointer)
	case serr.JSONPointer == "":
		return "request body must be a JSON object"
	default:
		return fmt.Sprintf("invalid value for field %q", serr.JSONPointer)
	}
}

// writeJSON は v を JSON としてレスポンスに書き込む。
func (a *api) writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	a.write(w, r, status, "application/json", v)
}

// problem は RFC 9457 の Problem Details を表す。
// https://www.rfc-editor.org/rfc/rfc9457
type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitzero"`
}

// writeProblem はエラーを Problem Details 形式でレスポンスに書き込む。
func (a *api) writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	a.write(w, r, status, "application/problem+json", problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
}

// writeError はエラーの種類に応じたステータスコードでエラーレスポンスを書き込む。
// モデルのエラーと HTTP のステータスコードの対応はここに集約する。
func (a *api) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if merr, ok := errors.AsType[*http.MaxBytesError](err); ok {
		a.writeProblem(w, r, http.StatusRequestEntityTooLarge,
			fmt.Sprintf("request body must be at most %d bytes", merr.Limit))
		return
	}
	if berr, ok := errors.AsType[*badRequestError](err); ok {
		a.writeProblem(w, r, http.StatusBadRequest, berr.Error())
		return
	}

	switch {
	case errors.Is(err, task.ErrInvalid):
		a.writeProblem(w, r, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, task.ErrNotFound):
		a.writeProblem(w, r, http.StatusNotFound, err.Error())
	default:
		// 想定外のエラーの詳細はクライアントに返さず、ログにだけ残す。
		a.logger.ErrorContext(r.Context(), "unexpected error", "err", err)
		a.writeProblem(w, r, http.StatusInternalServerError, "")
	}
}

func (a *api) write(w http.ResponseWriter, r *http.Request, status int, contentType string, v any) {
	// 途中まで書き込んだ後にエンコードに失敗しないよう、先にすべてエンコードする。
	body, err := json.Marshal(v)
	if err != nil {
		a.logger.ErrorContext(r.Context(), "failed to encode response", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		a.logger.WarnContext(r.Context(), "failed to write response", "err", err)
	}
}
