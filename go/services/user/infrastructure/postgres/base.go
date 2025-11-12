package postgres

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/patrickmn/go-cache"
	"golang.org/x/exp/slices"

	"github.com/kajirita2002/sns/go/pkg/dbtx"
	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/uow"
)

var ErrLengthMismatch = fmt.Errorf("postgres: create and update must have same length") //nolint:perfsprint

type Entity[T any] interface {
	FieldNames() []string
	FieldValues() []any
	MetaFieldNames() []string
	*T
}

type base[T any, P Entity[T], S ~[]*T] struct {
	read             *pgxpool.Pool
	write            *pgxpool.Pool
	table            string
	selectColumns    []string
	insertColumns    []string
	selectColumnsStr string
	canCache         bool
	cache            *cache.Cache
	builderPool      *sync.Pool
}

func newBase[T any, P Entity[T], S ~[]*T](read, write *pgxpool.Pool, table string, canSQLCache bool) *base[T, P, S] {
	const ttl = 10 * time.Minute
	var item P
	metaColumns := item.MetaFieldNames()
	insertColumns := item.FieldNames()
	selectColumns := make([]string, 0, len(insertColumns)+len(metaColumns))
	selectColumns = append(selectColumns, insertColumns...)
	selectColumns = append(selectColumns, metaColumns...)
	return &base[T, P, S]{
		read:             read,
		write:            write,
		table:            table,
		selectColumns:    selectColumns,
		insertColumns:    insertColumns,
		selectColumnsStr: strings.Join(selectColumns, ","),
		canCache:         canSQLCache,
		cache:            cache.New(ttl, ttl),
		builderPool:      newBuilderPool(),
	}
}

func newBuilderPool() *sync.Pool {
	return &sync.Pool{
		New: func() any {
			return &strings.Builder{}
		},
	}
}

func (b base[T, P, S]) getReadDB(ctx context.Context) dbtx.DBTx {
	if tx, ok := ctx.Value(uow.TxKey).(pgx.Tx); ok {
		return tx
	}
	return b.read
}

func (b base[T, P, S]) getWriteDB(ctx context.Context) dbtx.DBTx {
	if tx, ok := ctx.Value(uow.TxKey).(pgx.Tx); ok {
		return tx
	}
	return b.write
}

func (b base[T, P, S]) getBuilder() *strings.Builder {
	return b.builderPool.Get().(*strings.Builder) //nolint:forcetypeassert
}

func (b base[T, P, S]) putBuilder(builder *strings.Builder) {
	builder.Reset()
	b.builderPool.Put(builder)
}

type sqlParams struct {
	sql  string
	args []any
}

func (b base[T, P, S]) getSQL(key string) (string, []any, bool) {
	if !b.canCache {
		return "", nil, false
	}
	v, ok := b.cache.Get(key)
	if !ok {
		return "", nil, false
	}
	params, _ := v.(*sqlParams)
	return params.sql, params.args, true
}

func (b base[T, P, S]) setSQL(key, sql string, args []any) {
	if !b.canCache {
		return
	}
	b.cache.SetDefault(key, &sqlParams{sql: sql, args: args})
}

func (b base[T, P, S]) readQuery(ctx context.Context, sql string, args []any) (S, error) {
	rows, err := b.getReadDB(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()
	items, err := pgx.CollectRows(rows, rowToAddrOfStructByName[T])
	return items, errcode.New(err)
}

func (b base[T, P, S]) readQueryOne(ctx context.Context, sql string, args []any) (*T, error) {
	rows, err := b.getReadDB(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()
	item, err := pgx.CollectOneRow(rows, rowToAddrOfStructByName[T])
	return item, errcode.New(err)
}

func (b base[T, P, S]) writeQuery(ctx context.Context, sql string, args []any) (S, error) {
	rows, err := b.getWriteDB(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()
	items, err := pgx.CollectRows(rows, rowToAddrOfStructByName[T])
	return items, errcode.New(err)
}

func (b base[T, P, S]) writeQueryOne(ctx context.Context, sql string, args []any) (*T, error) {
	rows, err := b.getWriteDB(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()
	item, err := pgx.CollectOneRow(rows, rowToAddrOfStructByName[T])
	return item, errcode.New(err)
}

func (b base[T, P, S]) countQuery(ctx context.Context, sql string, args []any) (int, error) {
	var count int
	err := b.getReadDB(ctx).QueryRow(ctx, sql, args...).Scan(&count)
	return count, errcode.New(err)
}

func (b base[T, P, S]) buildCountQuery(pred any, args []any) (string, []any, error) {
	return sq.
		Select("COUNT(*)").
		From(b.table).
		Where(pred, args...).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) count(ctx context.Context, pred any, predArgs []any) (int, error) {
	sql, args, err := b.buildCountQuery(pred, predArgs)
	if err != nil {
		return 0, errcode.New(err)
	}
	var count int
	err = b.getReadDB(ctx).QueryRow(ctx, sql, args...).Scan(&count)
	return count, errcode.New(err)
}

func (b base[T, P, S]) buildCreateQuery(item P) (string, []any, error) {
	return sq.
		Insert(b.table).
		Columns(b.insertColumns...).
		Values(item.FieldValues()...).
		Suffix("RETURNING " + b.selectColumnsStr).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) create(ctx context.Context, item P) (P, error) {
	sql, args, err := b.buildCreateQuery(item)
	if err != nil {
		return nil, errcode.New(err)
	}
	item, err = b.writeQueryOne(ctx, sql, args)
	return item, errcode.New(err)
}

func (b base[T, P, S]) buildBatchCreateQuery(items S) (string, []any, error) {
	builder := sq.Insert(b.table).Columns(b.insertColumns...)
	for _, item := range items {
		builder = builder.Values(P(item).FieldValues()...)
	}
	return builder.
		Suffix("RETURNING " + b.selectColumnsStr).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) BatchCreate(ctx context.Context, items S) (S, error) {
	sql, args, err := b.buildBatchCreateQuery(items)
	if err != nil {
		return nil, errcode.New(err)
	}
	results, err := b.writeQuery(ctx, sql, args)
	return results, errcode.New(err)
}

func (b base[T, P, S]) buildGetQuery(id string) (string, []any, error) {
	// cache
	key := "get:" + id
	if b.canCache {
		sql, args, ok := b.getSQL(key)
		if ok {
			return sql, args, nil
		}
	}

	// build
	sql, args, err := sq.
		Select(b.selectColumns...).
		From(b.table).
		Where(sq.Eq{"Id": id}).
		PlaceholderFormat(sq.Dollar).ToSql()
	if b.canCache && err == nil {
		b.setSQL(key, sql, args)
	}
	return sql, args, errcode.New(err)
}

func (b base[T, P, S]) get(ctx context.Context, id string) (P, error) {
	sql, args, err := b.buildGetQuery(id)
	if err != nil {
		return nil, errcode.New(err)
	}
	item, err := b.readQueryOne(ctx, sql, args)
	return item, errcode.New(err)
}

func (b base[T, P, S]) buildBatchGetQuery(ids []string) (string, []any, error) {
	return sq.
		Select(b.selectColumns...).
		From(b.table).
		Where(sq.Eq{"Id": ids}).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) BatchGet(ctx context.Context, ids []string) (S, error) {
	sql, args, err := b.buildBatchGetQuery(ids)
	if err != nil {
		return nil, errcode.New(err)
	}
	items, err := b.readQuery(ctx, sql, args)
	return items, errcode.New(err)
}

type listParams struct {
	pred    sq.Sqlizer
	orderBy []string
	limit   int // -1 means no limit
	offset  int
	fields  []string
}

const UnlimitedListLimit int = -1

func (b base[T, P, S]) buildListQuery(params *listParams) (string, []any, error) {
	columns := params.fields
	if len(columns) == 0 {
		columns = b.selectColumns
	}
	builder := sq.
		Select(columns...).
		From(b.table).
		Where(params.pred).
		OrderBy(params.orderBy...).
		PlaceholderFormat(sq.Dollar)

	if params.limit >= 0 {
		builder = builder.Limit(uint64(params.limit)).Offset(uint64(params.offset)) //nolint:gosec
	}
	return builder.ToSql()
}

func (b base[T, P, S]) list(ctx context.Context, params *listParams) (S, error) {
	sql, args, err := b.buildListQuery(params)
	if err != nil {
		return nil, errcode.New(err)
	}
	items, err := b.readQuery(ctx, sql, args)
	return items, errcode.New(err)
}

func (b base[T, P, S]) buildUpdateQuery(id string, values map[string]any) (string, []any, error) {
	if slices.Contains(b.selectColumns, "UpdatedAt") {
		values["UpdatedAt"] = sq.Expr("EXTRACT(EPOCH FROM NOW())")
	}
	if slices.Contains(b.selectColumns, "DeletedAt") {
		values["DeletedAt"] = 0
	}

	return sq.
		Update(b.table).
		SetMap(values).
		Where(sq.Eq{"Id": id}).
		Suffix("RETURNING " + b.selectColumnsStr).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) update(ctx context.Context, id string, values map[string]any) (P, error) {
	sql, args, err := b.buildUpdateQuery(id, values)
	if err != nil {
		return nil, errcode.New(err)
	}
	item, err := b.writeQueryOne(ctx, sql, args)
	return item, errcode.New(err)
}

type updateParams struct {
	id     string
	values map[string]any
}

func (b base[T, P, S]) batchUpdate(ctx context.Context, params []*updateParams) (S, error) {
	// readQuery function
	items := make([]*T, 0, len(params))
	query := func(rows pgx.Rows) error {
		item, err := pgx.CollectOneRow(rows, rowToAddrOfStructByName[T])
		if err != nil {
			return errcode.New(err)
		}
		items = append(items, item)
		return nil
	}

	// batch
	batch := &pgx.Batch{}
	for i := range params {
		sql, args, err := b.buildUpdateQuery(params[i].id, params[i].values)
		if err != nil {
			return nil, errcode.New(err)
		}
		batch.Queue(sql, args...).Query(query)
	}
	err := b.write.SendBatch(ctx, batch).Close()
	return items, errcode.New(err)
}

func (b base[T, P, S]) buildCreateOrUpdateQuery(create P, update []string) (string, []any, error) {
	builder := b.getBuilder()
	defer b.putBuilder(builder)
	sort.Strings(update)
	for i, field := range update {
		_, _ = builder.WriteString(field)
		_, _ = builder.WriteString("=EXCLUDED.")
		_, _ = builder.WriteString(field)

		if i < len(update)-1 {
			_, _ = builder.WriteString(",")
		}
	}
	if slices.Contains(b.selectColumns, "DeletedAt") {
		_, _ = builder.WriteString(",")
		_, _ = builder.WriteString("DeletedAt=0")
	}

	if slices.Contains(b.selectColumns, "UpdatedAt") {
		_, _ = builder.WriteString(",")
		_, _ = builder.WriteString("UpdatedAt=EXTRACT(EPOCH FROM NOW())")
	}
	return sq.
		Insert(b.table).
		Columns(b.insertColumns...).
		Values(create.FieldValues()...).
		Suffix("ON CONFLICT (Id) DO UPDATE SET " + builder.String() + " RETURNING " + b.selectColumnsStr).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) CreateOrUpdate(ctx context.Context, create P, update []string) (P, error) {
	sql, args, err := b.buildCreateOrUpdateQuery(create, update)
	if err != nil {
		return nil, errcode.New(err)
	}
	item, err := b.writeQueryOne(ctx, sql, args)
	return item, errcode.New(err)
}

func (b base[T, P, S]) BatchCreateOrUpdate(ctx context.Context, create S, update []string) (S, error) {
	// readQuery function
	items := make([]*T, 0, len(create))
	query := func(rows pgx.Rows) error {
		item, err := pgx.CollectOneRow(rows, rowToAddrOfStructByName[T])
		if err != nil {
			return errcode.New(err)
		}
		items = append(items, item)
		return nil
	}

	// batch
	batch := &pgx.Batch{}
	for i := range create {
		sql, args, err := b.buildCreateOrUpdateQuery(create[i], update)
		if err != nil {
			return nil, errcode.New(err)
		}
		batch.Queue(sql, args...).Query(query)
	}
	err := b.getWriteDB(ctx).SendBatch(ctx, batch).Close()
	return items, errcode.New(err)
}

func (b base[T, P, S]) buildDeleteQuery(id string) (string, []any, error) {
	const valuesLength = 2
	values := make(map[string]any, valuesLength)
	values["DeletedAt"] = sq.Expr("EXTRACT(EPOCH FROM NOW())")
	if slices.Contains(b.selectColumns, "UpdatedAt") {
		values["UpdatedAt"] = sq.Expr("EXTRACT(EPOCH FROM NOW())")
	}
	return sq.
		Update(b.table).
		SetMap(values).
		Where(sq.Eq{"Id": id}).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) delete(ctx context.Context, id string) error {
	sql, args, err := b.buildDeleteQuery(id)
	if err != nil {
		return errcode.New(err)
	}
	_, err = b.getWriteDB(ctx).Exec(ctx, sql, args...)
	return errcode.New(err)
}

func (b base[T, P, S]) buildBatchDeleteQuery(ids []string) (string, []any, error) {
	const valuesLength = 2
	values := make(map[string]any, valuesLength)
	values["DeletedAt"] = sq.Expr("EXTRACT(EPOCH FROM NOW())")
	if slices.Contains(b.selectColumns, "UpdatedAt") {
		values["UpdatedAt"] = sq.Expr("EXTRACT(EPOCH FROM NOW())")
	}
	return sq.
		Update(b.table).
		SetMap(values).
		Where(sq.Eq{"Id": ids}).
		PlaceholderFormat(sq.Dollar).ToSql()
}

func (b base[T, P, S]) BatchDelete(ctx context.Context, ids []string) error {
	sql, args, err := b.buildBatchDeleteQuery(ids)
	if err != nil {
		return errcode.New(err)
	}
	_, err = b.getWriteDB(ctx).Exec(ctx, sql, args...)
	return errcode.New(err)
}
