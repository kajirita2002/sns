# リクエストID (`requestid`) パッケージガイドライン

## 1. 概要

`requestid` パッケージは、個々のリクエストを識別するための一意なIDを生成し、コンテキスト経由でアプリケーション全体に伝播させるための機能を提供します。
これにより、ログやトレースにおいて、特定のリクエストに関連する一連の処理を追跡することが容易になります。

## 2. 責務

- 短くてユニークなリクエストIDを生成する（内部的に `uid.ShortUUID` を使用）。
- リクエストIDを `context.Context` に格納する。
- コンテキストからリクエストIDを抽出する。
- gRPCやHTTPのミドルウェア/インターセプターを提供し、リクエストの入口でIDを自動的に生成・付与する。

## 3. 基本的な使い方

通常、リクエストIDの生成とコンテキストへの設定は、`requestidhttp` や `requestidgrpc` のミドルウェアによって自動的に行われます。

### HTTPミドルウェアの設定

```go
// main.go など
import (
    "net/http"
    "github.com/kajirita2002/sns/go/pkg/requestid/requestidhttp"
    "github.com/kajirita2002/sns/go/pkg/uid"
)

func main() {
    // ...
    idGenerator := uid.NewGenerator()
    requestIDMiddleware := requestidhttp.NewMiddleware(idGenerator)

    router := http.NewServeMux()
    router.HandleFunc("/", myHandler)

    // ミドルウェアを適用
    http.ListenAndServe(":8080", requestIDMiddleware(router))
}
```

### gRPCインターセプターの設定

```go
// main.go など
import (
    "google.golang.org/grpc"
    "github.com/kajirita2002/sns/go/pkg/requestid/requestidgrpc"
    "github.com/kajirita2002/sns/go/pkg/uid"
)

func main() {
    // ...
    idGenerator := uid.NewGenerator()
    server := grpc.NewServer(
        grpc.UnaryInterceptor(requestidgrpc.UnaryServerInterceptor(idGenerator)),
    )
    // ...
}
```

### アプリケーションコードでの利用

ミドルウェアやインターセプターによってコンテキストに格納されたリクエストIDは、`FromContext` を使ってどこからでも取得できます。
`log` パッケージは、このリクエストIDを自動的にログフィールドに含めます。

```go
import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/requestid"
    "github.com/kajirita2002/sns/go/pkg/log"
)

func (u *myUsecase) DoSomething(ctx context.Context) {
    // コンテキストからリクエストIDを取得
    reqID := requestid.FromContext(ctx)

    // logパッケージは自動で "x-request-id" フィールドを付与する
    u.logger.Info(ctx, "Doing something", log.String("custom_id", reqID)) // この例では手動でも追加
}
```

## 4. 主要な関数

- **`New() string`**: 新しいリクエストIDを生成します。
- **`NewContext(ctx, requestID)`**: リクエストIDを含む新しいコンテキストを返します。
- **`FromContext(ctx)`**: コンテキストからリクエストIDを抽出します。存在しない場合は空文字列を返します。

### サブパッケージ

- **`requestidhttp`**: HTTPサーバー用のミドルウェアを提供します。
- **`requestidgrpc`**: gRPCクライアント・サーバー用のインターセプターを提供します。