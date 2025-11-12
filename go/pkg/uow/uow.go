package uow

import (
    "context"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/kajirita2002/sns/go/pkg/errcode"
)

// TxKey is a key for context value.
var TxKey = struct{}{}

type UnitOfWork interface {
    // DoInTx はトランザクション内で処理を実行する
    DoInTx(ctx context.Context, f func(txCtx context.Context) error) error
}

type unitOfWorkImpl struct {
    pool *pgxpool.Pool
}

func NewUnitOfWork(pool *pgxpool.Pool) UnitOfWork {
    return &unitOfWorkImpl{pool: pool}
}

func (u *unitOfWorkImpl) DoInTx(ctx context.Context, f func(txCtx context.Context) error) error {
    tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{})
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    // トランザクションオブジェクトをContextに含める
    txCtx := context.WithValue(ctx, TxKey, tx)

    // コールバック関数（実際のビジネスロジック）を実行
    if err := f(txCtx); err != nil {
        return errcode.New(err) // エラーがあればロールバックが実行される
    }

    // すべて成功したらコミット
    return tx.Commit(ctx)
}