# Unit of Work (`uow`) パッケージガイドライン

## 1. 概要

`uow` パッケージは、データベース操作を単一のトランザクション内で実行するための Unit of Work (UoW) パターンを実装します。
これにより、複数のリポジトリ操作をアトミックに実行し、ビジネスロジックの一貫性を保証します。

## 2. 責務

- データベーストランザクションの開始、コミット、ロールバックを抽象化する。
- `DoInTx` メソッドを提供し、渡された関数を単一のトランザクション内で実行する。
- トランザクションオブジェクト (`pgx.Tx`) をコンテキスト経由でリポジトリ層に伝播させる。

## 3. 基本的な使い方

`UnitOfWork` インターフェースは、通常 `usecase` 層で利用されます。
`DoInTx` メソッドのコールバック関数内で、複数のリポジトリメソッドを呼び出します。

### Usecaseでの利用例

```go
package usecase

import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/uow"
)

type UserUsecaseImpl struct {
    uow         uow.UnitOfWork
    userRepo    UserRepository
    profileRepo ProfileRepository
}

// ... NewUserUsecase ...

func (u *UserUsecaseImpl) CreateUserWithProfile(ctx context.Context, name string, profileData string) error {
    // DoInTx を使ってトランザクションを開始
    return u.uow.DoInTx(ctx, func(txCtx context.Context) error {
        // txCtx にはトランザクション情報が含まれている

        // 1. ユーザーを作成
        user, err := u.userRepo.Create(txCtx, name)
        if err != nil {
            return err // エラーを返すとトランザクションがロールバックされる
        }

        // 2. プロフィールを作成
        if err := u.profileRepo.Create(txCtx, user.ID, profileData); err != nil {
            return err // ここでエラーが発生しても、userRepo.Createの操作はロールバックされる
        }

        // 3. 何か他の操作...

        return nil // nilを返すとトランザクションがコミットされる
    })
}
```

### Repositoryでの利用例

リポジトリ層は、コンテキストからトランザクションオブジェクトを取得してDB操作を実行する `Querier` を実装する必要があります。

```go
package repository

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/kajirita2002/sns/go/pkg/uow"
)

// Querier はトランザクションまたはDBプールへのクエリを実行するインターフェース
type Querier interface {
    Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
    Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}


// db or tx
func querier(ctx context.Context, pool *pgxpool.Pool) Querier {
	if tx, ok := ctx.Value(uow.TxKey).(Querier); ok {
		return tx
	}
	return pool
}

type userRepositoryImpl struct {
    pool *pgxpool.Pool
}

func (r *userRepositoryImpl) Create(ctx context.Context, name string) (*model.User, error) {
    q := querier(ctx, r.pool)

    // q はトランザクション内であれば pgx.Tx、そうでなければ pgxpool.Pool として振る舞う
    err := q.QueryRow(ctx, "INSERT INTO users (name) VALUES ($1) RETURNING id", name).Scan(&userID)
    // ...

    return user, nil
}
```

`querier` ヘルパー関数は、コンテキストに `uow.TxKey` が存在するかどうかを確認します。
- 存在する場合： `DoInTx` の内側で呼び出されているため、トランザクションオブジェクト (`pgx.Tx`) を返します。
- 存在しない場合： トランザクション外での呼び出しであるため、DBコネクションプール (`*pgxpool.Pool`) を返します。

これにより、リポジトリのメソッドはトランザクションの内外を意識することなく、同じように実装できます。

## 4. 主要なコンポーネント

- **`UnitOfWork` インターフェース**: `DoInTx` メソッドを定義します。
- **`DoInTx(ctx, f)`**: トランザクション内で関数 `f` を実行します。`f` がエラーを返すとロールバックし、`nil` を返すとコミットします。
- **`TxKey`**: トランザクションオブジェクトをコンテキストに格納するためのキーです。
