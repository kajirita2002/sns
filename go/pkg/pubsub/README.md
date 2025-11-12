# Pub/Sub (`pubsub`) パッケージガイドライン

## 1. 概要

`pubsub` パッケージは、Google Cloud Pub/Sub を利用するためのクライアントラッパーを提供します。
メッセージの非同期的な発行（Publish）と、サブスクリプションからのメッセージ受信（Subscribe/Poll）を簡単に行うためのインターフェースを抽象化します。

## 2. 責務

- `Publisher` インターフェースを通じて、特定のトピックへのメッセージ発行を抽象化する。
- `Subscriber` インターフェースを通じて、特定のサブスクリプションからのメッセージポーリングとハンドリングを抽象化する。
- Google Cloud Pub/Sub クライアントの初期化と設定を簡略化する。

## 3. 主要なコンポーネントと使い方

### `Publisher`

メッセージを発行するためのインターフェースです。

- **`NewPublisher(ctx, projectID, serviceName, topic, opts...)`**: 新しい `Publisher` を生成します。
- **`Publish(ctx, msg)`**: 同期的にメッセージを発行し、完了を待ちます。リトライ処理も内包しています。
- **`PublishAsync(ctx, msg)`**: 非同期にメッセージを発行します。即座に `PublishResult` を返し、バックグラウンドで発行処理が行われます。

#### Publisherの利用例

```go
import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/pubsub"
)

func main() {
    ctx := context.Background()
    publisher, err := pubsub.NewPublisher(ctx, "my-project", "my-service", "my-topic")
    if err != nil {
        // handle error
    }
    defer publisher.Stop()

    msg := pubsub.PublishMessage{
        Data:       []byte("Hello, Pub/Sub!"),
        Attributes: map[string]string{"type": "greeting"},
    }

    // 非同期で発行
    result, err := publisher.PublishAsync(ctx, msg)
    if err != nil {
        // handle error
    }

    // 発行完了を待つ場合
    serverID, err := result.Get(ctx)
    if err != nil {
        // handle error
    }
    fmt.Printf("Published a message; msg ID: %v\n", serverID)
}
```

### `Subscriber` (`poller`)

サブスクリプションからメッセージを継続的に受信（ポーリング）するためのインターフェースです。

- **`NewPoller(ctx, projectID, serviceName, subscription, opts...)`**: 新しい `Subscriber`（`poller`）を生成します。
- **`Run(ctx)`**: メッセージの受信を開始します。このメソッドはブロッキングです。
- **`Stop()`**: メッセージの受信を安全に停止します。
- **`WithHandler(h)`**: メッセージを受信したときに実行されるコールバック関数を指定するオプションです。ハンドラが `true` を返すとメッセージはAckされ、`false` を返すとNackされます。

#### Subscriberの利用例

```go
import (
    "context"
    "fmt"
    "github.com/kajirita2002/sns/go/pkg/pubsub"
)

// メッセージを処理するハンドラ関数
func messageHandler(ctx context.Context, id string, data []byte, attrs pubsub.Attributes) bool {
    fmt.Printf("Got message: %s (ID: %s)\n", string(data), id)
    // 正常に処理できたら true を返す
    return true
}

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // ハンドラを指定してPollerを作成
    poller, err := pubsub.NewPoller(ctx, "my-project", "my-service", "my-subscription", pubsub.WithHandler(messageHandler))
    if err != nil {
        // handle error
    }

    // 別ゴルーチンでメッセージ受信を開始
    go func() {
        if err := poller.Run(ctx); err != nil {
            fmt.Printf("Poller stopped with error: %v\n", err)
        }
    }()

    fmt.Println("Listening for messages...")
    // ... アプリケーションのシャットダウン処理 ...
    // poller.Stop() を呼んで安全に停止する
}
```
