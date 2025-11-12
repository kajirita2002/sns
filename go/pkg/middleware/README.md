# ミドルウェア (`middleware`) パッケージガイドライン

## 1. 概要

`middleware` パッケージは、HTTPサーバーで利用される共通のミドルウェアを提供します。
これらのミドルウェアは、リクエストのライフサイクルに割り込み、認証、ロギング、CORS、パニックリカバリなどの横断的な関心事を処理します。

## 2. 責務

- HTTPリクエストに対する共通の前処理・後処理を提供する。
- 認証、認可、アクセスログ、CORS、リカバリなどの機能を提供する。
- 各ミドルウェアは、標準の `http.Handler` を受け取り、`http.Handler` を返すインターフェースに準拠する。

## 3. 主要なサブパッケージ

`middleware` パッケージは、機能ごとにサブパッケージに分かれています。

### `accesslog`

HTTPリクエストのアクセスログを生成し、Pub/Subなどの外部システムに出力します。
リクエストのパス、メソッド、ステータスコード、レイテンシ、ユーザー情報などを記録します。

- **`NewAccessLog(...)`**: アクセスログミドルウェアのインスタンスを生成します。
- **`Handler(h http.Handler)`**: ミドルウェアのメインハンドラ。

### `authorization`

JWTに基づいた認証・認可機能を提供します。

- **`NewMiddleware(...)`**: 認証・認可ミドルウェアのインスタンスを生成します。
- **`Authenticate(h http.Handler)`**: リクエストヘッダーのJWTを検証し、成功すればユーザー情報をコンテキストに格納します。認証されていないリクエストも後続のハンドラに渡します。
- **`Authorize(h http.Handler)`**: 認証済みであるか、あるいはホワイトリストに登録されたパスであるかをチェックします。条件を満たさない場合は `401 Unauthorized` を返します。

### `cors`

Cross-Origin Resource Sharing (CORS) のためのヘッダーを処理します。
許可するオリジンをYAMLファイルで柔軟に設定できます。

- **`NewRules(path)`**: YAMLファイルからオリジン検証ルールを読み込みます。
- **`Middleware(rules, ...)`**: CORS処理を行うミドルウェアを返します。

### `recovery`

HTTPハンドラ内で発生した `panic` をキャッチし、サーバーのクラッシュを防ぎます。
リカバリ後、`500 Internal Server Error` を返し、エラーレポートサービス（Bugsnagなど）にパニック情報を送信します。

- **`NewMiddleware(...)`**: リカバリミドルウェアのインスタンスを生成します。
- **`Handler(h http.Handler)`**: パニックをリカバリするハンドラ。

### `trafficrouter`

Istioのトラフィックルーティングを制御するための `X-Request-Tenancy` ヘッダーを、マイクロサービス間のgRPCリクエストやHTTPリクエストに伝播させます。

- **`NewHTTPMiddleware(h http.Handler)`**: HTTPリクエスト間でヘッダーを伝播させるミドルウェア。
- **`NewUnaryServerInterceptor()`**: gRPCサーバーでヘッダーを伝播させるインターセプター。

## 4. 使い方

各ミドルウェアは、`main.go` やサーバーのセットアップを行う箇所でチェイン（連鎖）させて使用します。
実行順序が重要になる場合があるため、注意が必要です。
一般的には、`recovery` -> `accesslog` -> `cors` -> `authorization.Authenticate` -> `authorization.Authorize` -> ... -> `chi.Router` のような順序で適用されます。

```go
// main.go の一部

// ... 各ミドルウェアのインスタンスを生成 ...
recoveryMiddleware := recovery.NewMiddleware(...)
accesslogMiddleware := accesslog.NewAccessLog(...)
corsMiddleware := cors.Middleware(...)
authMiddleware := authorization.NewMiddleware(...)

// ルーターを定義
router := chi.NewRouter()
// ... ルートの定義 ...

// ミドルウェアをチェイン
handler := recoveryMiddleware.Handler(
    accesslogMiddleware.Handler(
        corsMiddleware(
            authMiddleware.Authenticate(
                authMiddleware.Authorize(router),
            ),
        ),
    ),
)

// サーバーを起動
http.ListenAndServe(":8080", handler)
```
