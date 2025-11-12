# トレース (`trace`) パッケージガイドライン

## 1. 概要

`trace` パッケージは、マイクロサービス全体で分散トレーシングを容易に実装するための統一されたインターフェースと機能を提供します。
OpenTelemetry をベースにしており、Datadog, GCP Trace, OTLP準拠の各種バックエンドへのトレースデータのエクスポートをサポートします。

## 2. 責務

- トレーシングバックエンド（OpenTelemetryなど）のライフサイクル管理（初期化、シャットダウン）。
- `Tracer` インターフェースを提供し、アプリケーションコードが特定のバックエンド実装に依存しないようにする。
- `StartSpan` 関数を通じて、コンテキストをまたがる親子関係を持つスパンを簡単に作成する。
- スパンに属性（`Attribute`）やイベントを追加するためのユーティリティを提供。
- エラーが発生した際に、スパンにエラー情報を記録する。

## 3. 基本的な使い方

`Tracer` の初期化は `cmd` 層で行われ、DIを通じて各コンポーネントに渡されるため、通常は直接初期化コードを記述する必要はありません。

### 新しいスパンの開始

特定の処理のパフォーマンスを計測したり、処理の流れを可視化したりするために、手動でスパンを作成できます。
`trace.StartSpan` を呼び出すと、現在のコンテキストに存在する親スパンを自動的に見つけ、その子スパンとして新しいスパンを作成します。

```go
import "github.com/kajirita2002/sns/go/pkg/trace"

func (s *myService) someComplexOperation(ctx context.Context, data string) (err error) {
    // "someComplexOperation" という名前で新しいスパンを開始
    ctx, span := trace.StartSpan(ctx, "someComplexOperation")
    // 関数が終了する際に、エラーがあれば記録してスパンを終了する
    defer span.End(trace.WithError(err))

    // ... 時間のかかる処理 ...

    return nil
}
```

### スパンへの属性の追加

`SetAttributes` メソッドと `trace.Attr*` ヘルパー関数を使って、スパンにキーと値のペアで情報を追加できます。
これにより、トレースデータを後から検索・分析する際に役立ちます。

```go
func (s *myService) processUserData(ctx context.Context, userID string) {
    ctx, span := trace.StartSpan(ctx, "processUserData")
    defer span.End()

    // スパンに属性を追加
    span.SetAttributes(
        trace.AttrString("user.id", userID),
        trace.AttrBool("user.is_premium", true),
    )

    // ...
}
```

### エラーの記録

`span.End()` に `trace.WithError(err)` オプションを渡すか、`span.RecordError(err)` を呼び出すことで、スパンにエラー情報を記録できます。
これにより、トレース上でエラーが発生した箇所がハイライトされます。

```go
// 方法1: span.End() で記録
defer span.End(trace.WithError(err))

// 方法2: 明示的に記録
if err != nil {
    span.RecordError(err)
    span.SetStatus(trace.SpanStatusError, "operation failed")
    return err
}
```

## 4. 主要な機能

- **`StartSpan(ctx, name, ...)`**: 新しいスパンを開始します。
- **`SpanFromContext(ctx)`**: コンテキストから現在のスパンを取得します。
- **`span.End(...)`**: スパンを終了します。`WithError` オプションでエラーを記録できます。
- **`span.SetAttributes(...)`**: スパンに属性を追加します。
- **`span.RecordError(...)`**: スパンにエラーイベントを記録します。
- **`span.AddEvent(...)`**: スパンにカスタムイベントを追加します。
- **`AttrString`, `AttrInt`, `AttrBool`など**: 型付けされた属性を作成するためのヘルパー群。

## 5. 設定

トレーシングの挙動は主に環境変数によって制御されます。

- `ABM_TRACE_ENABLED`: `true` に設定するとトレーシングが有効になります。
- `ABM_TRACE_BACKEND_TYPES`: 使用するバックエンドを指定します（例: `otel`）。
- `ABM_TRACE_OTEL_SAMPLE_RATE`: サンプリングレートを `0.0` から `1.0` の間で指定します。
- `ABM_TRACE_OTEL_DDOTEL_EXPORTER_ENABLED`: Datadogエクスポーターを有効にするか。
- `ABM_TRACE_OTEL_GCPTRACE_EXPORTER_ENABLED`: GCP Traceエクスポーターを有効にするか。