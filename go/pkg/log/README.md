# ログ (`log`) パッケージガイドライン

## 1. 概要

`log` パッケージは、マイクロサービス全体で一貫した構造化ロギングを実現するための統一インターフェースを提供します。
内部的には `zap` を利用していますが、将来的に別のライブラリに移行した場合でも、利用側のコード変更が不要になるように抽象化されています。

## 2. 責務

- アプリケーション全体で利用可能な `Logger` インターフェースの提供。
- ログレベル（Debug, Info, Warn, Error, Fatal）に応じたログ出力。
- コンテキストからトレースIDやリクエストIDを自動的に抽出し、ログに付与。
- `serviceContext`（サービス名、バージョン、環境）などの共通情報をログに付与。
- 出力形式（Console, JSON, GCP）の切り替え機能。

## 3. 基本的な使い方

通常、`Logger` インスタンスは `cmd` 層で生成され、DI（依存性注入）を通じて各レイヤーに渡されるため、開発者が直接インスタンスを生成する必要はほとんどありません。

UsecaseやRepositoryなどでログを出力する場合は、コンストラクタで `log.Logger` を受け取り、それを利用します。

```go
package usecase

import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/log"
)

type UserUsecaseImpl struct {
    logger log.Logger
    // ... 他の依存関係
}

func NewUserUsecase(logger log.Logger, /* ... */) UserUsecase {
    return &UserUsecaseImpl{
        logger: logger.NewChildWithName("userUsecase"), // 子ロガーを作成
        // ...
    }
}

func (u *UserUsecaseImpl) GetUser(ctx context.Context, id string) (*dto.User, error) {
    // Infoレベルのログを出力。トレースIDなどが自動で付与される。
    u.logger.Info(ctx, "getting user", log.String("user_id", id))

    // エラーが発生した場合
    if err != nil {
        u.logger.Error(ctx, "failed to get user", log.Error(err))
        return nil, err
    }

    return user, nil
}
```

## 4. 主要な機能

### 構造化フィールド

`log.String`, `log.Int`, `log.Bool`, `log.Error` などのヘルパー関数を用いて、キーと値のペアで構造化された情報をログに追加します。

```go
logger.Info(ctx, "update process",
    log.String("userID", "user-123"),
    log.Int("retryCount", 3),
    log.Bool("isSuccess", true),
)
```

### 子ロガー (Child Logger)

`NewChildWithName` や `NewChildWithFields` を使うことで、特定のコンテキストを持つ子ロガーを生成できます。子ロガーは親のフィールドをすべて継承します。

```go
// "userUsecase" という名前空間を持つ子ロガーを作成
usecaseLogger := logger.NewChildWithName("userUsecase")

// 特定のフィールドを常時持つ子ロガーを作成
requestLogger := logger.NewChildWithFields(log.String("request_id", reqID))
requestLogger.Info(ctx, "processing request")
```

### `LogFielder` インターフェース

任意の構造体をログ出力する際に、出力内容をカスタマイズできます。
構造体に `LogFields() []log.Field` メソッドを実装することで、`log.Any` や `log.Fielder` で渡した際にそのメソッドが呼ばれ、指定したフィールドのみが出力されます。これはパスワードなどの機密情報をマスキングするのに役立ちます。

```go
// baseconfig/errorreportconfig.log.gen.go の例
func (m *BugSnagConfig) LogFields() []log.Field {
	if m == nil {
		return nil
	}
	fields := make([]log.Field, 0, 1)

	// APIキーはマスキングして出力
	if m.ApiKey != "" {
		fields = append(fields, log.String("ApiKey", "*****"))
	}

	return fields
}

// ログ出力側
logger.Info(ctx, "bugsnag config", log.Any("bugsnag", cfg.BugSnag))
```

## 5. 設定

ロガーの挙動は主に環境変数によって制御されます。

- `ABM_LOG_LEVEL`: ログの最低レベル (`debug`, `info`, `warn`, `error`)。デフォルトは `info`。
- `ABM_LOG_ENCODER`: ログの出力形式 (`console`, `json`, `gcp`)。デフォルトは `json`。
- `ABM_LOG_ENABLED`: `false` に設定すると、すべてのログが出力されなくなります（`NoopLogger`が使用されます）。