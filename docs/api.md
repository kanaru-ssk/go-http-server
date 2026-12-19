# API 仕様

## 共通事項

- リクエストとレスポンスのボディは JSON (UTF-8)。
- リクエストボディの上限は 1 MiB。
- 未知のフィールドや重複したフィールドを含むリクエストは `400 Bad Request` になる。フィールド名は大文字と小文字を区別する。
- 日時は [RFC 3339] 形式の文字列。
- ID は UUID (version 7) の文字列。

[RFC 3339]: https://www.rfc-editor.org/rfc/rfc3339

## Task

| フィールド  | 型     | 説明                                                    |
| ----------- | ------ | ------------------------------------------------------- |
| `id`        | string | タスクの ID                                             |
| `title`     | string | タイトル。1〜100 文字。前後の空白は取り除いて保存される |
| `status`    | string | `"todo"` (未完了) または `"done"` (完了)                |
| `createdAt` | string | 作成日時                                                |
| `updatedAt` | string | 最終更新日時                                            |

```json
{
  "id": "01a28e90-6332-7a71-af9a-0b40edceb06a",
  "title": "牛乳を買う",
  "status": "todo",
  "createdAt": "2026-12-19T13:49:16.9786499Z",
  "updatedAt": "2026-12-19T13:49:16.9786499Z"
}
```

## エンドポイント

### `GET /healthz`

サーバーが起動していることを確認する。

- `200 OK`

```json
{ "status": "ok" }
```

### `GET /tasks`

すべてのタスクを作成日時の昇順で返す。

- `200 OK`

```
{ "tasks": [ Task, ... ] }
```

### `POST /tasks`

タスクを作成する。作成直後の `status` は `"todo"`。

リクエスト:

```json
{ "title": "牛乳を買う" }
```

- `201 Created`: 作成した Task を返す。`Location` ヘッダーに作成したタスクの URL (`/tasks/{id}`) を設定する。
- `400 Bad Request`, `413 Request Entity Too Large`, `422 Unprocessable Entity`

### `GET /tasks/{id}`

タスクを取得する。

- `200 OK`: Task を返す。
- `404 Not Found`

### `PATCH /tasks/{id}`

タスクを部分更新する。指定したフィールドだけを更新し、省略したフィールドは変更しない。

リクエスト (すべて省略可能):

```json
{ "title": "豆乳を買う", "status": "done" }
```

- `200 OK`: 更新後の Task を返す。
- `400 Bad Request`, `404 Not Found`, `413 Request Entity Too Large`, `422 Unprocessable Entity`

### `DELETE /tasks/{id}`

タスクを削除する。

- `204 No Content`
- `404 Not Found`

## エラーレスポンス

API のハンドラが返すエラーは [RFC 9457] の Problem Details 形式で、`Content-Type` は `application/problem+json`。

```json
{
  "type": "about:blank",
  "title": "Unprocessable Entity",
  "status": 422,
  "detail": "invalid task: title must not be empty"
}
```

| フィールド | 説明                                                             |
| ---------- | ---------------------------------------------------------------- |
| `type`     | 常に `"about:blank"` (HTTP ステータスコード以上の意味を持たない) |
| `title`    | HTTP ステータスコードの説明                                      |
| `status`   | HTTP ステータスコード                                            |
| `detail`   | エラーの詳細。`500` の場合は省略される                           |

| ステータスコード               | 発生する条件                                                         |
| ------------------------------ | -------------------------------------------------------------------- |
| `400 Bad Request`              | リクエストボディが JSON として不正、または未知のフィールドを含む     |
| `404 Not Found`                | 指定した ID のタスクが存在しない (ID が UUID として不正な場合も含む) |
| `413 Request Entity Too Large` | リクエストボディが 1 MiB を超える                                    |
| `422 Unprocessable Entity`     | 値がルールに違反している (空のタイトル、不正なステータスなど)        |
| `500 Internal Server Error`    | 想定外のエラー。詳細はサーバーのログにだけ出力する                   |

存在しないパスへのリクエスト (`404`) や、パスは存在するがメソッドが対応していないリクエスト (`405 Method Not Allowed`、`Allow` ヘッダー付き) には、`net/http` の `ServeMux` がテキスト形式で応答する。

[RFC 9457]: https://www.rfc-editor.org/rfc/rfc9457
