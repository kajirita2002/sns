# gRPC (`grpc`) パッケージガイドライン

## 1. 概要

`grpc` パッケージは、gRPCクライアントの接続設定や、サーバーのヘルスチェック機能に関するユーティリティを提供します。

## 2. 責務

- gRPCクライアント接続のための共通設定（タイムアウト、キープアライブ、リトライポリシーなど）を提供する。
- gRPCサーバーのヘルスチェックエンドポイント（`grpc.health.v1.Health`）の実装を提供する。
- HTTP経由でgRPCサーバーの準備完了（readiness）をチェックするためのハンドラを提供する。

## 3. 主要なサブパッケージと機能

### `grpc` (ルート)

- **`NewClientConfig()`**: gRPCクライアントのデフォルト設定（`ClientConfigParams`）を生成します。
- **`NewClientConn(ctx, addr, conf)`**: 指定された設定でgRPCクライアント接続（`*grpc.ClientConn`）を確立します。

#### クライアント接続の例

```go
import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/grpc"
    "google.golang.org/grpc"
)

func main() {
    // デフォルト設定を取得
    clientConfig := grpc.NewClientConfig()
    // 必要に応じて設定をカスタマイズ
    clientConfig.DialTimeout = 10 * time.Second
    clientConfig.Interceptors = []grpc.UnaryClientInterceptor{
        // ... カスタムインターセプター
    }

    // gRPC接続を確立
    conn, err := grpc.NewClientConn(context.Background(), "localhost:50051", clientConfig)
    if err != nil {
        // handle error
    }
    defer conn.Close()

    // ... gRPCクライアントを使ってRPCを呼び出す ...
}
```

### `health` サブパッケージ

gRPC標準のヘルスチェックプロトコルを実装します。

- **`NewServer(ctx)`**: gRPCヘルスチェックサーバーの実装を返します。`ctx` がキャンセルされると、ステータスが `NOT_SERVING` に変わります。
- **`Register(s *grpc.Server, srv health.HealthServer)`**: gRPCサーバーにヘルスチェックサービスを登録します。
- **`NewReadiness(ctx, addr, userAgent)`**: HTTPの `/readiness` エンドポイントを提供するための `Readiness` ハンドラを生成します。これは指定された `addr` のgRPCヘルスチェックエンドポイントをポーリングします。
- **`RegisterReadiness(mux *http.ServeMux, rd *Readiness)`**: `http.ServeMux` に `/readiness` ハンドラを登録します。

#### サーバーでのヘルスチェック設定例

```go
import (
    "google.golang.org/grpc"
    "github.com/kajirita2002/sns/go/pkg/grpc/health"
)

func main() {
    grpcServer := grpc.NewServer()

    // gRPCヘルスチェックサーバーを登録
    healthServer := health.NewServer(context.Background()) // アプリケーションのライフサイクルに合わせたコンテキストを渡す
    health.Register(grpcServer, healthServer)

    // ... 他のサービスを登録 ...

    // HTTPサーバーでReadinessプローブを公開
    mux := http.NewServeMux()
    readinessHandler := health.NewReadiness(context.Background(), ":50051", "my-app")
    health.RegisterReadiness(mux, readinessHandler)
    go http.ListenAndServe(":8081", mux)

    // gRPCサーバーを起動
    // ...
}
```
