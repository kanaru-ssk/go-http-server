# アーキテクチャ

## 設計方針

- **標準ライブラリだけで実装する。** ルーティング、JSON、ログ、ID の生成、テストまで、すべて Go の標準ライブラリで実装する。
- **層は最小限にする。** HTTP の入出力を扱う `internal/httpapi` と、機能ごとのモデルを置く `internal/model/` の 2 つに分ける。
- **依存は一方向にする。** `cmd/server` → `internal/httpapi` → `internal/model/*` の向きにだけ依存し、モデルは HTTP を知らない。
- **インターフェースは差し替える境界にだけ置く。** 実装を差し替える前提があるのは永続化 (`task.Store`) だけなので、インターフェースはそこにだけ定義する。

ディレクトリ構成は Go 公式の [Organizing a Go module](https://go.dev/doc/modules/layout#server-project) のサーバープロジェクトの構成に従い、コマンドを `cmd/` に、サーバーの実装を `internal/` に置く。`internal/` 配下のパッケージはこのモジュールの外からは import できない。

```
internal/
├── httpapi/      # HTTP の入出力 (MVC の Controller と View に相当)
└── model/        # 機能ごとのモデル (MVC の Model に相当)
    └── task/
```

```mermaid
flowchart LR
    main["cmd/server"] --> httpapi["internal/httpapi"]
    main --> task["internal/model/task"]
    httpapi --> task
```

### model の意味

ここでの model は MVC の Model と同じく、**データ・ルール・ユースケース・永続化をまとめた機能単位**を指す。構造体だけを集めた場所ではない。API のリクエストやレスポンスの型は `httpapi` に置き、model には置かない。

`internal/httpapi` は、リクエストを解釈して model を呼び出す Controller と、結果を JSON にする View の役割を兼ねる。

## cmd/server

アプリケーションのエントリーポイント。次のことだけを行う。

1. 環境変数から設定を読み込む (`PORT`)。
2. 依存を組み立てる (`MemoryStore` → `Service` → `http.Handler`)。
3. `http.Server` を起動し、`SIGINT` / `SIGTERM` を受け取ったら処理中のリクエストを待ってから終了する (Graceful shutdown)。

`os.Exit` は `defer` を実行しないため、処理は `run` 関数に書いてエラーを返し、`main` は終了コードを決めるだけにしている。

`http.Server` にはタイムアウトを設定し、応答の遅いクライアントに接続を占有されないようにしている。サーバー内部のエラーログ (`ErrorLog`) も `slog.NewLogLogger` で構造化ログに揃えている。

## internal/model/task

タスク管理のモデル。HTTP の詳細に依存せず、永続化は `Store` インターフェースを通して行う。

| ファイル      | 内容                                                            |
| ------------- | --------------------------------------------------------------- |
| `task.go`     | `Task`・`Status`・`Patch` の型、ルール (バリデーション)、エラー |
| `service.go`  | ユースケース (`Service`) と永続化のインターフェース (`Store`)   |
| `memstore.go` | `Store` のメモリ上の実装 (`MemoryStore`)                        |

- **ルールは `task.go` に集約する。** タイトルの正規化と長さの制限、ステータスの値の検証などは `Task` の作成 (`newTask`) と更新 (`Task.apply`) の中で行う。
- **`Service` はユースケースの入口。** HTTP 以外 (CLI、gRPC、バッチ処理など) からも同じように呼び出せる。
- **`Store.Update` は「読み取り → 変更 → 保存」をアトミックに行う。** 変更内容を関数で受け取ることで、トランザクションを管理するための抽象を別に用意せずに、同時更新による更新の消失を防ぐ。データベースで実装する場合は、トランザクション内で `SELECT ... FOR UPDATE` と `UPDATE` を行う形に対応する。
- **エラーは番兵エラー (`ErrNotFound`、`ErrInvalid`) で表す。** 呼び出し側は `errors.Is` で種類を判定する。`ErrInvalid` をラップしたエラーのメッセージはクライアントに返しても安全な内容にしている。
- **時刻は `time.Now` を直接使う。** テストでは `testing/synctest` の偽の時計で時刻を固定するため、時計のインターフェースを注入する必要がない。
- **ID は `uuid.NewV7` で生成する。** UUIDv7 は生成順に並ぶため、データベースの主キーにも使いやすい。

## internal/httpapi

HTTP 層。リクエストを解析して `task.Service` を呼び出し、結果を JSON で返す。

| ファイル        | 内容                                                             |
| --------------- | ---------------------------------------------------------------- |
| `handler.go`    | `NewHandler` (すべてのルートの登録) と共通の依存                 |
| `task.go`       | `/tasks` のハンドラと、リクエスト・レスポンスの型                |
| `json.go`       | JSON の読み書き、Problem Details、エラーとステータスコードの対応 |
| `middleware.go` | リクエストのログ出力                                             |

- **ルートは `NewHandler` に集約する。** この関数を見ればすべてのエンドポイントが分かる。Go 1.22 以降の `ServeMux` のパターン (`"GET /tasks/{id}"` など) でメソッドとパスパラメータを指定し、パスパラメータは `Request.PathValue` で取り出す。
- **ハンドラにはルールを書かない。** ハンドラは「リクエストの解析 → `Service` の呼び出し → レスポンスの書き込み」だけを行う。
- **レスポンスの型をモデルの型と分ける。** JSON のフィールド名や形式は API の都合で決め、モデルの型にフィールドを追加しても自動的に API に露出しないようにする。
- **エラーとステータスコードの対応は `writeError` に集約する。**

| エラー                           | ステータスコード                                       |
| -------------------------------- | ------------------------------------------------------ |
| `*http.MaxBytesError`            | `413 Request Entity Too Large`                         |
| `*badRequestError` (JSON の不正) | `400 Bad Request`                                      |
| `task.ErrInvalid`                | `422 Unprocessable Entity`                             |
| `task.ErrNotFound`               | `404 Not Found`                                        |
| その他                           | `500 Internal Server Error` (詳細はログにだけ出力する) |

### JSON の扱い

JSON の読み書きには Go 1.27 で追加された `encoding/json/v2` を使う。v1 (`encoding/json`) よりも安全なデフォルトになっている。

- 重複したフィールド名や不正な UTF-8 を拒否する。
- フィールド名の大文字と小文字を区別する。
- nil のスライスを `null` ではなく `[]` として出力する。

これに加えて `json.RejectUnknownMembers(true)` で未知のフィールドを拒否し、フィールド名の打ち間違いを検出できるようにしている。省略したフィールドを無視する `PATCH` では特に重要になる。

`json.SemanticError` のメッセージには Go の型名が含まれるため、クライアントにはフィールドの位置 (JSON Pointer) だけを含むメッセージに変換して返す。

## テスト

| パッケージ            | 方針                                                                                                      |
| --------------------- | --------------------------------------------------------------------------------------------------------- |
| `internal/model/task` | `Service` のルールと `MemoryStore` の並行安全性を確認する                                                 |
| `internal/httpapi`    | `NewHandler` が返すハンドラに `httptest` でリクエストを送り、ステータスコード・ヘッダー・ボディを確認する |

- 時刻に依存するテストは `synctest.Test` の中で実行する。バブル内の時計は 2000-01-01 00:00:00 UTC から始まり、`time.Sleep` で即座に進むため、作成日時や更新日時を正確に検証できる。
- テスト中のログは `t.Output()` に出力し、失敗したテストや `go test -v` のときだけ表示されるようにしている。

## 拡張する場合

### エンドポイントを追加する

1. 必要なら `task.go` にルールを、`task.Service` にメソッドを追加する。
2. `internal/httpapi/task.go` にハンドラを追加する。
3. `NewHandler` にルートを追加する。
4. `internal/httpapi/handler_test.go` にテストを追加する。

### リソースを追加する

`internal/model/task` と同じ構成で新しいパッケージ (例: `internal/model/user`) を作り、`internal/httpapi` にハンドラを追加して、`cmd/server` で組み立てる。

モデル同士は直接 import しない (例: `task` から `user` を import しない)。逆向きの依存が必要になった時点で循環参照になるためである。複数のモデルをまたぐ処理は、それらに依存する上位のパッケージに置く。

- **読み取り (JOIN が必要なものなど)**: 専用のパッケージ (例: `internal/model/taskview`) を作り、結果の型と `Store` インターフェースを定義する。データベースで実装する場合は、その `Store` の実装で JOIN を書く。
- **書き込み (複数のモデルを同時に更新するもの)**: 同時に更新しないと整合性が保てないなら、まず 1 つのモデルにまとめるべきかを検討する。別のモデルのままにする場合は、両方の `Service` を呼ぶ上位のパッケージを作る。

### データベースを使う

`database/sql` と各データベースのドライバを使って `task.Store` を実装し、`cmd/server/main.go` の `task.NewMemoryStore()` と差し替える。モデルのほかのコードと HTTP 層を変更する必要はない。なお、ドライバは外部モジュールになるため、このリポジトリの範囲外としている。

### ミドルウェアを追加する

`http.Handler` を受け取って `http.Handler` を返す関数を作り、`NewHandler` で `logRequests` と同じように重ねる。ブラウザから Cookie を使って認証する API にする場合は、CSRF 対策に `http.CrossOriginProtection` (Go 1.25 以降) を使える。

## 含めていないもの

サンプルとしての汎用性を保つため、次のものは意図的に含めていない。

- 外部ライブラリ (ルーター、バリデーション、ロガー、設定の読み込みなど)
- データベースへの永続化
- 認証・認可
- OpenAPI などのスキーマ定義 (API の仕様は [API 仕様](api.md) に記載している)
