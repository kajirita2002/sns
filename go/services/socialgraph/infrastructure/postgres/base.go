package postgres

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/uow"
)

type base[T any, PT interface{ *T }, L interface{ ~[]PT }] struct {
	read    *pgxpool.Pool
	write   *pgxpool.Pool
	table   string
	softDel bool
}

func newBase[T any, PT interface{ *T }, L interface{ ~[]PT }](read, write *pgxpool.Pool, table string, softDel bool) *base[T, PT, L] {
	return &base[T, PT, L]{
		read:    read,
		write:   write,
		table:   table,
		softDel: softDel,
	}
}

type listParams struct {
	pred    sq.And
	orderBy []string
	limit   uint64
	offset  uint64
}

const defaultOrderBy = "CreatedAt DESC"

const (
	maxPageSize = 100
	minPageSize = 1
)

func (b *base[T, PT, L]) list(ctx context.Context, params *listParams) (L, error) {
	tx, ok := ctx.Value(uow.TxKey).(pgx.Tx)
	var rows pgx.Rows
	var err error

	builder := sq.
		Select("*").
		From(b.table).
		Where(params.pred).
		OrderBy(params.orderBy...).
		Limit(params.limit).
		Offset(params.offset).
		PlaceholderFormat(sq.Dollar)

	sql, args, err := builder.ToSql()
	if err != nil {
		return nil, errcode.New(err)
	}

	if ok {
		rows, err = tx.Query(ctx, sql, args...)
	} else {
		rows, err = b.read.Query(ctx, sql, args...)
	}
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()

	list, err := pgx.CollectRows(rows, rowToAddrOfStructByName[T])
	if err != nil {
		return nil, errcode.New(err)
	}

	return list, nil
}

func (b *base[T, PT, L]) create(ctx context.Context, entity PT) (PT, error) {
	tx, ok := ctx.Value(uow.TxKey).(pgx.Tx)

	sql, args, err := sq.Insert(b.table).
		Columns(entity.FieldNames()...).
		Values(entity.FieldValues()...).
		Suffix("RETURNING *").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, errcode.New(err)
	}

	var row pgx.Row
	if ok {
		row = tx.QueryRow(ctx, sql, args...)
	} else {
		row = b.write.QueryRow(ctx, sql, args...)
	}

	created, err := rowToAddrOfStructByName[T](row)
	if err != nil {
		return nil, errcode.New(err)
	}

	return created, nil
}

func (b *base[T, PT, L]) delete(ctx context.Context, id string) error {
	tx, ok := ctx.Value(uow.TxKey).(pgx.Tx)

	builder := sq.
		Delete(b.table).
		Where(sq.Eq{"Id": id}).
		PlaceholderFormat(sq.Dollar)

	if b.softDel {
		builder = sq.
			Update(b.table).
			Set("DeletedAt", sq.Expr("EXTRACT(EPOCH FROM NOW())")).
			Where(sq.Eq{"Id": id}).
			Suffix("RETURNING *").
			PlaceholderFormat(sq.Dollar)
	}

	sql, args, err := builder.ToSql()
	if err != nil {
		return errcode.New(err)
	}

	if ok {
		_, err = tx.Exec(ctx, sql, args...)
	} else {
		_, err = b.write.Exec(ctx, sql, args...)
	}
	return errcode.New(err)
}

func (b *base[T, PT, L]) getWriteDB(ctx context.Context) pgx.Tx {
	if tx, ok := ctx.Value(uow.TxKey).(pgx.Tx); ok {
		return tx
	}
	return b.write
}

func (b *base[T, PT, L]) get(ctx context.Context, id string) (PT, error) {
	tx, ok := ctx.Value(uow.TxKey).(pgx.Tx)

	sql, args, err := sq.Select("*").From(b.table).
		Where(sq.Eq{"Id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, errcode.New(err)
	}

	var row pgx.Row
	if ok {
		row = tx.QueryRow(ctx, sql, args...)
	} else {
		row = b.read.QueryRow(ctx, sql, args...)
	}

	entity, err := rowToAddrOfStructByName[T](row)
	if err != nil {
		return nil, errcode.New(err)
	}

	return entity, nil
}

func (b *base[T, PT, L]) update(ctx context.Context, id string, update map[string]any) (PT, error) {
	tx, ok := ctx.Value(uow.TxKey).(pgx.Tx)

	builder := sq.Update(b.table).
		Where(sq.Eq{"Id": id}).
		Suffix("RETURNING *").
		PlaceholderFormat(sq.Dollar)

	for column, value := range update {
		builder = builder.Set(column, value)
	}

	sql, args, err := builder.ToSql()
	if err != nil {
		return nil, errcode.New(err)
	}

	var row pgx.Row
	if ok {
		row = tx.QueryRow(ctx, sql, args...)
	} else {
		row = b.write.QueryRow(ctx, sql, args...)
	}

	entity, err := rowToAddrOfStructByName[T](row)
	if err != nil {
		return nil, errcode.New(err)
	}

	return entity, nil
}
