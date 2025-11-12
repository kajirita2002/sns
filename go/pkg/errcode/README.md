# エラーコード (`errcode`) パッケージガイドライン

## 1. 概要

`errcode` パッケージは、アプリケーション全体で一貫したエラーハンドリングを提供するためのフレームワークです。
Goの標準エラーをラップし、gRPCステータスコードに変換可能なアプリケーション固有のエラーコード、スタックトレース、および追加情報を提供します。

## 2. 責務

- アプリケーション固有のエラーコード（`Code`）を定義する。
- 標準エラーをラップして、スタックトレースを持つ `errcode.Error` 型を生成する。
- `pgx.ErrNoRows` などの特定のエラーを、`CodeNotFound` のような適切なアプリケーションエラーコードに自動的にマッピングする。
- `validator.ValidationErrors` を `CodeInvalidArgument` にマッピングする。
- gRPCのステータスコードを `errcode.Code` に変換する。
- `errcode.Error` をgRPCの `status.Error` に変換する。

## 3. 基本的な使い方

### エラーのラップ

リポジトリ層や他の外部ライブラリから返されたエラーは、`errcode.New()` を使ってラップします。これにより、スタックトレースが付与され、エラーの種類に応じて適切な `Code` が設定されます。

```go
import "github.com/kajirita2002/sns/go/pkg/errcode"

func (r *userRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
    user, err := r.db.QueryRow(ctx, "SELECT ...", id).Scan(...)
    if err != nil {
        // pgx.ErrNoRows は自動的に CodeNotFound に変換される
        return nil, errcode.New(err)
    }
    return user, nil
}
```

### 特定のエラーコードでのエラー生成

ビジネスロジックの中で明示的に特定のエラーを返したい場合は、`NewNotFound` や `NewInvalidArgument` などのヘルパー関数を使用します。

```go
func (u *userUsecase) GetUser(ctx context.Context, id string) (*model.User, error) {
    if id == "" {
        return nil, errcode.NewInvalidArgument("user id must not be empty")
    }

    user, err := u.repo.FindByID(ctx, id)
    if err != nil {
        // リポジトリから返されたラップ済みのエラーをそのまま返す
        return nil, err
    }
    if user == nil {
        // このケースは通常リポジトリで処理されるが、Usecaseで判定する場合の例
        return nil, errcode.NewNotFound("user with id %s not found", id)
    }

    return user, nil
}
```

### エラーコードの判定

`IsNotFound` や `IsAlreadyExists` などの関数を使って、エラーの種類を判定できます。

```go
user, err := userUsecase.GetUser(ctx, "some-id")
if err != nil {
    if errcode.IsNotFound(err) {
        // ユーザーが見つからなかった場合の特別な処理
    } else {
        // その他のエラー処理
    }
}
```

## 4. 主要な機能

- **`New(err error) error`**: 既存のエラーをラップします。`pgx.ErrNoRows` などを自動で解釈します。
- **`NewNotFound(format string, a ...interface{}) error`**: `CodeNotFound` のエラーを生成します。
- **`NewInvalidArgument(format string, a ...interface{}) error`**: `CodeInvalidArgument` のエラーを生成します。
- **`NewAlreadyExists(format string, a ...interface{}) error`**: `CodeAlreadyExists` のエラーを生成します。
- **`IsNotFound(err error) bool`**: エラーが `CodeNotFound` かどうかを判定します。
- **`IsInvalidArgument(err error) bool`**: エラーが `CodeInvalidArgument` かどうかを判定します。
- **`GetCode(err error) Code`**: エラーから `Code` を抽出します。
- **`NewGrpcError(err error) error`**: `errcode.Error` を `status.Error` に変換します。これは主にgRPCのレスポンスを返す箇所で使用されます。

## 5. エラーコードとgRPCステータスコードのマッピング

| `errcode.Code` | `grpc.Code` |
| :--- | :--- |
| `CodeUnknown` | `codes.Unknown` |
| `CodeInvalidArgument` | `codes.InvalidArgument` |
| `CodePermissionDenied` | `codes.PermissionDenied` |
| `CodeNotFound` | `codes.NotFound` |
| `CodeForbidden` | `codes.PermissionDenied` |
| `CodeAlreadyExists` | `codes.AlreadyExists` |
| `CodeInternal` | `codes.Internal` |
| `CodeUnavailable` | `codes.Unavailable` |
| `CodeCancelled` | `codes.Canceled` |
| ... | ... |
