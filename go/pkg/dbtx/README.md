# DBTX (`dbtx`) パッケージガイドライン

## 1. 概要

`dbtx` パッケージは、データベースへのクエリ実行操作を抽象化するためのインターフェース `DBTx` を提供します。
このインターフェースは、`*pgxpool.Pool`（コネクションプール）と `pgx.Tx`（トランザクション）の両方が満たすように設計されています。

## 2. 責務

- データベースに対するクエリ実行（`Exec`, `Query`, `QueryRow`, `SendBatch`）の共通インターフェースを定義する。
- リポジトリ層の実装が、具体的なDB接続（プールかトランザクションか）に依存しないようにする。

## 3. 使い方

このパッケージは直接的に利用されることは少なく、主に `uow` パッケージと連携するリポジトリ層で、そのシグネチャとして利用されます。

リポジトリのメソッドは、`DBTx` インターフェースを受け取ることで、トランザクションの内外どちらのコンテキストでも動作できるようになります。

### リポジトリでの利用例

```go
package repository

import (
    "context"
    "github.com/kajirita2002/sns/go/pkg/dbtx"
)

// UserRepositoryImpl は DBTx に依存する
type UserRepositoryImpl struct {
    db dbtx.DBTx
}

func NewUserRepository(db dbtx.DBTx) *UserRepositoryImpl {
    return &UserRepositoryImpl{db: db}
}

// Create メソッドは、渡された dbtx.DBTx を使ってクエリを実行する
func (r *UserRepositoryImpl) Create(ctx context.Context, name string) (*model.User, error) {
    var userID int64
    err := r.db.QueryRow(ctx, "INSERT INTO users (name) VALUES ($1) RETURNING id", name).Scan(&userID)
    if err != nil {
        return nil, err
    }
    // ...
    return &model.User{ID: userID, Name: name}, nil
}
```

`uow` パッケージと組み合わせることで、`dbtx.DBTx` には `pgx.Tx`（トランザクション時）または `*pgxpool.Pool`（非トランザクション時）が渡されます。
詳細は `uow` パッケージの `README.md` を参照してください。

## 4. インターフェース定義

```go
// DBTx は pgxpool.Pool と pgx.Tx の両方が満たすメソッドを定義します。
type DBTx interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
  Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
  QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}
```
