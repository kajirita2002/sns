# プロファイリング (`profile`) パッケージガイドライン

## 1. 概要

`profile` パッケージは、アプリケーションのパフォーマンスプロファイリングを有効にし、外部のプロファイリングサービス（Datadog, GCP Cloud Profiler, Pyroscope）にデータを送信するための機能を提供します。

## 2. 責務

- `Profiler` インターフェースを通じて、プロファイリングの開始と停止を抽象化する。
- Datadog, GCP, Pyroscopeなど、複数のプロファイリングバックエンドをサポートする。
- `MultiProfiler` を用いて、複数のバックエンドに同時にプロファイルデータを送信する。
- アプリケーション起動時にプロファイラを初期化し、シャットダウン時に安全に停止する。

## 3. 基本的な使い方

プロファイリングは、通常 `cmd` 層でアプリケーションの起動時に有効化されます。`appcmd` を利用している場合、開発者が直接コードを記述する必要はほとんどありません。

### `appcmd` を使わない場合（手動でのセットアップ）

```go
import (
    "context"
    "os"
    "os/signal"
    "syscall"

    "github.com/kajirita2002/sns/go/pkg/log"
    "github.com/kajirita2002/sns/go/pkg/profile"
)

func main() {
    ctx := context.Background()
    logger := log.New()

    // 環境変数に基づいてプロファイラを初期化し、開始する
    stopProfiler, err := profile.Start(ctx, logger)
    if err != nil {
        logger.Fatal(ctx, "failed to start profiler", log.Error(err))
    }
    // アプリケーション終了時にプロファイラを停止する
    defer stopProfiler()

    logger.Info(ctx, "Application started. Profiling is active.")

    // ... アプリケーションのメインロジック ...

    // シグナルを待って正常にシャットダウン
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    logger.Info(ctx, "Shutting down server...")
}
```

## 4. 主要な機能

- **`Start(ctx, logger)`**: 環境変数に基づいて `Profiler` を初期化し、プロファイリングを開始します。停止用の関数 `StopFunc` を返します。
- **`NewProfilerFromConfig(...)`**: 設定情報から `Profiler` のインスタンスを生成します。
- **`Profiler` インターフェース**: `Start()` と `Stop()` メソッドを持ちます。
  - `DatadogProfiler`: Datadogにプロファイルデータを送信します。
  - `GCPProfiler`: GCP Cloud Profilerにデータを送信します。
  - `PyroscopeProfiler`: Pyroscopeにデータを送信します。
  - `MultiProfiler`: 複数のプロファイラを同時に実行します。

## 5. 設定

プロファイリングの挙動は、主に環境変数によって制御されます。

- **`ABM_PROFILE_ENABLED`**: `true` に設定するとプロファイリングが有効になります。
- **`ABM_PROFILE_BACKEND_TYPES`**: 使用するバックエンドをカンマ区切りで指定します（例: `datadog,pyroscope`）。
- **`ABM_PROFILE_RESOURCE_TYPES`**: 収集するプロファイルの種類をカンマ区切りで指定します（`cpu`, `heap`, `block`, `mutex`, `goroutine`）。
- **`ABM_PROFILE_DATADOG_AGENT_HOST`**: Datadog Agentのホスト名。
- **`ABM_PROFILE_PYROSCOPE_ADDRESS`**: Pyroscopeサーバーのアドレス。