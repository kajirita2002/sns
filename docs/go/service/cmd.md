# アプリケーション起動 (`cmd`) 実装ガイドライン

## 1. 概要

`cmd/server` パッケージは、アプリケーションの起動と終了に関するすべてのロジックを管理します。これには、依存関係の注入（DI）、サーバーの起動、およびGraceful Shutdownの処理が含まれます。

## 2. 基本原則

- **単一責務**: `cmd` パッケージの責務は、アプリケーションを「組み立てて起動する」ことのみです。ビジネスロジックやAPIハンドリングのロジックは含みません。
- **依存関係の注入 (DI)**: アプリケーションの各コンポーネント（Repository, Usecase, Handlerなど）は、`cmd` 層でインスタンス化され、コンストラクタを通じて依存するオブジェクトが注入されます。
- **Graceful Shutdown**: `SIGTERM` や `SIGINT` などのシグナルを受け取った際に、実行中のリクエストが完了するのを待ってから安全にアプリケーションを終了させる仕組みを実装します。

## 3. 実装ガイドライン

- **`App` 構造体**: `server.go` に `App` 構造体を定義し、アプリケーション全体で必要となる設定やコンポーネント（ロガー、DBコネクションプールなど）をフィールドとして保持します。
- **`NewApp`**: アプリケーションの初期化を行います。主に設定ファイルの読み込みを担当します。
- **`NewService` / `Run`**: DIコンテナとしての役割を果たします。`NewService` のようなメソッド内で、依存関係の注入を行い、最終的にgRPCサービスなどの準備が整ったオブジェクトを返します。
- **リソースの解放**: `pgxpool` のコネクションプールなど、アプリケーションが使用するリソースは、`defer` や `execClose` のような仕組みを用いて、アプリケーション終了時に確実に解放します。

## 4. 実装例: `user/cmd/server/server.go`

```go
package server

import (
	"context"
	// ... 他のimport
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres"
	"github.com/kajirita2002/sns/go/services/user/interface/handler/grpc"
	"github.com/kajirita2002/sns/go/services/user/usecase/command"
	"github.com/kajirita2002/sns/go/services/user/usecase/query"
)

type App struct {
    // ... Appのフィールド
}

func NewApp(logger log.Logger) (*App, error) { /* ... */ }

// NewService は依存関係を解決し、gRPCサービスを構築します。
func (a *App) NewService(ctx context.Context, tracer trace.Tracer) (*grpc.Service, func(), error) {
	// 1. データベースコネクションプールを生成
	writeUserPool, err := a.newPostgresUserWritePool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(writeUserPool.Close)

	readUserPool, err := a.newPostgresUserReadPool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(readUserPool.Close)

	// 2. Repository層をインスタンス化
	userRepository := postgres.NewUserRepository(readUserPool, writeUserPool)
	userReader := postgres.NewUserReader(readUserPool)
	userProfileRepository := postgres.NewUserProfileRepository(readUserPool, writeUserPool, tokenSecret)

	// 3. Usecase層をインスタンス化 (Repositoryを注入)
	userUsecase := command.NewUserUsecase(userRepository)
	userQuery := query.NewUserQuery(userReader)
	userProfileQuery := query.NewUserProfileQuery(userProfileRepository)

	// 4. Handler/Service層をインスタンス化 (Usecaseを注入)
	service := grpc.NewService(userUsecase, userQuery, userProfileQuery)
	return service, a.execClose, nil
}

// ... close処理など ...
```
