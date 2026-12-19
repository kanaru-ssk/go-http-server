# go-http-server

Go の標準ライブラリだけで HTTP サーバー (JSON API) を実装するサンプルリポジトリです。外部モジュールには依存しません。

題材としてタスク管理の CRUD API を実装しています。新しいプロジェクトのひな形や、標準ライブラリによる実装の参考として使えるよう、構成はシンプルに保っています。

## 特徴

| 機能                                                | 使用している標準ライブラリ |
| --------------------------------------------------- | -------------------------- |
| メソッドとパスパラメータによるルーティング          | `net/http` (`ServeMux`)    |
| 厳格な JSON の読み書き                              | `encoding/json/v2`         |
| [RFC 9457] (Problem Details) 形式のエラーレスポンス | `encoding/json/v2`         |
| 構造化ログ                                          | `log/slog`                 |
| UUIDv7 による ID の生成                             | `uuid`                     |
| Graceful shutdown                                   | `os/signal`, `net/http`    |
| 時刻に依存する処理の決定的なテスト                  | `testing/synctest`         |

[RFC 9457]: https://www.rfc-editor.org/rfc/rfc9457

## 必要なもの

- Go 1.27 以上
- Docker (コンテナで動かす場合)

## 起動方法

```sh
go run ./cmd/server
```

デフォルトでは 8080 番ポートで待ち受けます。ポートは環境変数 `PORT` で変更できます。

```sh
PORT=3000 go run ./cmd/server
```

Docker で起動する場合:

```sh
docker build -t go-http-server .
docker run --rm -p 8080:8080 go-http-server
```

## API

| メソッド | パス          | 説明             |
| -------- | ------------- | ---------------- |
| `GET`    | `/healthz`    | ヘルスチェック   |
| `GET`    | `/tasks`      | タスクの一覧     |
| `POST`   | `/tasks`      | タスクの作成     |
| `GET`    | `/tasks/{id}` | タスクの取得     |
| `PATCH`  | `/tasks/{id}` | タスクの部分更新 |
| `DELETE` | `/tasks/{id}` | タスクの削除     |

リクエストとレスポンスの詳細は [API 仕様](docs/api.md) を参照してください。

### 動作確認

```sh
# 作成
curl -i -X POST localhost:8080/tasks -d '{"title":"牛乳を買う"}'

# 作成時のレスポンスに含まれる id を変数に入れておく
ID=01a28e90-6332-7a71-af9a-0b40edceb06a

# 一覧・取得
curl -i localhost:8080/tasks
curl -i localhost:8080/tasks/$ID

# 部分更新
curl -i -X PATCH localhost:8080/tasks/$ID -d '{"status":"done"}'

# 削除
curl -i -X DELETE localhost:8080/tasks/$ID
```

## ディレクトリ構成

```
.
├── cmd/
│   └── server/       # エントリーポイント (設定の読み込み、依存の組み立て、起動と終了)
├── internal/
│   ├── httpapi/      # HTTP 層 (ルーティング、リクエストの解析、レスポンスの生成)
│   └── model/
│       └── task/     # タスクのモデル (データ、ルール、ユースケース、永続化)
├── docs/             # ドキュメント
└── Dockerfile
```

設計の詳細は [アーキテクチャ](docs/architecture.md) を参照してください。

## 開発

```sh
go test -race ./...   # テスト
go vet ./...          # 静的解析
go fix -diff ./...    # 最新の書き方に沿っているかの確認 (差分があれば表示)
```

プルリクエストでは GitHub Actions が、フォーマット、`go fix`、`go vet`、テスト、ビルド、Docker イメージのビルドを確認します。

## ドキュメント

- [API 仕様](docs/api.md)
- [アーキテクチャ](docs/architecture.md)
