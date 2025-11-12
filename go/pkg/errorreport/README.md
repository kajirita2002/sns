# エラーレポート (`errorreport`) パッケージガイドライン

## 1. 概要

`errorreport` パッケージは、アプリケーションで発生した未ハンドリングなエラーやパニックを、外部のエラー監視サービス（例: BugSnag）に通知するための統一されたインターフェースを提供します。

## 2. 責務

- `Reporter` インターフェースを通じて、エラー通知処理を抽象化する。
- BugSnagなどの具体的なエラー監視サービスへの通知を実装する。
- 複数のバックエンド（BugSnag, etc.）を同時に利用するための `MultiReporter` を提供する。
- エラー通知時に、リクエスト情報、ユーザーID、カスタムメタデータなどの追加情報を付与する機能を提供する。

## 3. 基本的な使い方

通常、`Reporter` インスタンスは `cmd` 層で生成され、DIを通じて `recovery` ミドルウェアなどに渡されます。開発者が直接 `Report` メソッドを呼び出すことは稀です。

### `recovery` ミドルウェアとの連携

`recovery` ミドルウェアは、キャッチしたパニックを `errorreport.Reporter` を使って通知します。

```go
// go/pkg/middleware/recovery/recovery.go の一部 (簡略化)

import "github.com/kajirita2002/sns/go/pkg/errorreport"

type middleware struct {
    reporter errorreport.Reporter
    // ...
}

func (m *middleware) Handler(h http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if rec := recover(); rec != nil {
                err, _ := rec.(error)

                // エラーレポートを送信
                go m.reporter.Report(
                    r.Context(),
                    err,
                    errorreport.WithHTTPRequest(r),
                    errorreport.WithUserID(jwt.FromContext(r.Context()).UserID),
                )

                w.WriteHeader(http.StatusInternalServerError)
            }
        }()
        h.ServeHTTP(w, r)
    })
}
```

### 手動でのエラーレポート

パニックではないが、監視したい重要なエラーを手動でレポートすることも可能です。

```go
func (s *myService) processImportantTask(ctx context.Context) error {
    err := doSomething()
    if err != nil {
        // これはクリティカルではないが監視したいエラー
        s.errorReporter.Report(ctx, err,
            errorreport.WithSeverityWarning(), // 重大度をWarningに設定
            errorreport.WithMetadata("task_info", map[string]any{"task_id": 123}),
        )
        return nil // エラーは返すが必要はない
    }
    return nil
}
```

## 4. 主要な機能

- **`NewReporterFromConfig(...)`**: 設定情報から `Reporter` のインスタンスを生成します。
- **`reporter.Report(ctx, err, opts...)`**: エラーを通知します。
- **オプション (`Option`)**: `Report` メソッドに渡すことで、追加情報を付与できます。
  - `WithHTTPRequest(*http.Request)`: HTTPリクエスト情報を付与します。
  - `WithUserID(string)`: ユーザーIDを付与します。
  - `WithMetadata(category, data)`: カスタムメタデータを付与します。
  - `WithSeverityInfo()`, `WithSeverityWarning()`, `WithSeverityError()`: エラーの重大度を設定します。

## 5. 設定

エラーレポート機能の挙動は、主に環境変数によって制御されます。

- `ABM_ERROR_REPORT_ENABLED`: `true` に設定すると有効になります。
- `ABM_ERROR_REPORT_BACKEND_TYPES`: 使用するバックエンドを指定します（例: `bugsnag`）。
- `ABM_ERROR_REPORT_BUGSNAG_API_KEY`: BugSnagのAPIキー。