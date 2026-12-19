# API 設計

## 概要

RPC スタイルの HTTP API

## 命名規則

パスは以下の命名規則に従う。

```
POST /<serviceName>/<version>/<useCaseName>/<methodName>

例: POST /core/v1/task/done
```

- 単語は `lowerCamelCase` で統一
- `<serviceName>` はマイクロサービス化を想定して設定、モノリス時は`core`というサービス名を使う。
- `<useCaseName>`, `<methodName>` は`usecase`ディレクトリ配下の構造体名、メソッド名に合わせる。
- `<methodName>` は常にパスに指定し、処理の種別（読み取り/更新など）はメソッド名のプレフィックスで判断できるようにする。取得処理は`get*`, `list*` のプレフィックスを付ける。

### 通常の CRUD のメソッド名

```
POST /core/v1/task/create
POST /core/v1/task/get
POST /core/v1/task/update
POST /core/v1/task/delete
```

## API スキーマ定義

OpenAPI などを使うとスキーマファイルの管理コストがかかるため用意しない。

代わりに、ソースコードから API のパス、リクエスト、レスポンスを読み取りやすくする。

`cmd/httpserver/main.go`を見れば全てのエンドポイントが分かる。

```go
// cmd/httpserver/main.go
mux.HandleFunc("GET /healthz", handler.HandleGetHealthz)

mux.HandleFunc("POST /core/v1/task/get", taskHandler.HandleGetV1)
mux.HandleFunc("POST /core/v1/task/list", taskHandler.HandleListV1)
mux.HandleFunc("POST /core/v1/task/create", taskHandler.HandleCreateV1)
mux.HandleFunc("POST /core/v1/task/update", taskHandler.HandleUpdateV1)
mux.HandleFunc("POST /core/v1/task/delete", taskHandler.HandleDeleteV1)
mux.HandleFunc("POST /core/v1/task/done", taskHandler.HandleDoneV1)
```

handler のコードを追えばリクエスト、レスポンスの内容が分かる。

```go
// interface/http/handler/task.go

// POST /core/v1/task/get
func (h *TaskHandler) HandleGetV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request struct {
		ID string `json:"id"`
	}

	// 型のパースだけinterfaceレイヤーで行う。
	// 詳細なバリデーションはusecase以降で行う。
	// 400, 413
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		response.RenderDecodeError(ctx, w, "handler.TaskHandler.HandleGetV1", err)
		return
	}

	t, err := h.taskUseCase.Get(ctx, request.ID)
	if err != nil {
		response.RenderError(ctx, w, "handler.TaskHandler.HandleGetV1", err, []response.ErrResMap{
			// 400
			{Err: task.ErrInvalidID, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidID},
			// 404
			{Err: task.ErrNotFound, StatusCode: http.StatusNotFound, ErrorCode: response.ErrNotFound},
			// 500: 上記以外
		})
		return
	}

	// 200
	response.RenderJson(ctx, w, http.StatusOK, response.MapTask(t))
}
```

## エラーレスポンス

エラー時はステータスコードと共に、以下の形式の JSON を返す。

```json
{ "errorCode": "NOT_FOUND" }
```

- `errorCode` は `interface/http/response` 配下で定義する。
- ルーティングに一致しない場合も JSON を返す（404: `NOT_FOUND`、405: `METHOD_NOT_ALLOWED`）。
- リクエストボディの上限は 1 MiB。超えた場合は 413: `REQUEST_BODY_TOO_LARGE` を返す。
- usecase が返したエラーとレスポンスの対応は handler ごとに `[]response.ErrResMap` で定義し、`response.RenderError` に渡す。どれにも該当しない場合は 500: `INTERNAL_SERVER_ERROR` を返す。
- ログは 4xx を Warn、5xx を Error で出力する。
