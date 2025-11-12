package server

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/trace"
	"github.com/kajirita2002/sns/go/pkg/trace/tracepostgres"
)

func (a *App) newPostgresPostWritePool(ctx context.Context, tracer trace.Tracer) (*pgxpool.Pool, error) {
	if a.PostgresPost == nil {
		return nil, errcode.NewInternal("server: PostgresPost is required")
	}
	connString := "postgres://" + a.PostgresPost.User + ":" + a.PostgresPost.Password + "@" + a.PostgresPost.WriteHost + ":" + strconv.FormatUint(uint64(a.PostgresPost.Port), 10) + "/" + a.PostgresPost.Database
	parsedConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errcode.New(err)
	}

	parsedConfig.MaxConnLifetime = a.PostgresPost.MaxConnLifetime
	parsedConfig.MaxConnLifetimeJitter = a.PostgresPost.MaxConnLifetimeJitter
	parsedConfig.MaxConnIdleTime = a.PostgresPost.MaxConnIdleTime
	parsedConfig.MaxConns = a.PostgresPost.WriteMaxConns
	parsedConfig.MinConns = a.PostgresPost.WriteMinConns
	parsedConfig.HealthCheckPeriod = a.PostgresPost.HealthCheckPeriod
	parsedConfig.ConnConfig.ConnectTimeout = a.PostgresPost.ConnectTimeout
	parsedConfig.ConnConfig.Tracer = tracepostgres.NewPgxTracer(tracepostgres.WithTracer(tracer))

	// set fallbacks
	fallbacks := make([]*pgconn.FallbackConfig, a.PostgresPost.FallbacksCount)
	for i := range fallbacks {
		fallbacks[i] = &pgconn.FallbackConfig{
			Host: a.PostgresPost.WriteHost,
			Port: a.PostgresPost.Port,
		}
	}
	parsedConfig.ConnConfig.Config.Fallbacks = fallbacks

	pool, err := pgxpool.NewWithConfig(ctx, parsedConfig)
	if err != nil {
		return nil, errcode.New(err)
	}
	return pool, nil
}

func (a *App) newPostgresPostReadPool(ctx context.Context, tracer trace.Tracer) (*pgxpool.Pool, error) {
	if a.PostgresPost == nil {
		return nil, errcode.NewInternal("server: PostgresMediaV2 is required")
	}
	connString := "postgres://" + a.PostgresPost.ViewerUser + ":" + a.PostgresPost.ViewerPassword + "@" + a.PostgresPost.ReadHost + ":" + strconv.FormatUint(uint64(a.PostgresPost.Port), 10) + "/" + a.PostgresPost.Database
	parsedConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errcode.New(err)
	}

	parsedConfig.MaxConnLifetime = a.PostgresPost.MaxConnLifetime
	parsedConfig.MaxConnLifetimeJitter = a.PostgresPost.MaxConnLifetimeJitter
	parsedConfig.MaxConnIdleTime = a.PostgresPost.MaxConnIdleTime
	parsedConfig.MaxConns = a.PostgresPost.ReadMaxConns
	parsedConfig.MinConns = a.PostgresPost.ReadMinConns
	parsedConfig.HealthCheckPeriod = a.PostgresPost.HealthCheckPeriod
	parsedConfig.ConnConfig.ConnectTimeout = a.PostgresPost.ConnectTimeout
	parsedConfig.ConnConfig.Tracer = tracepostgres.NewPgxTracer(tracepostgres.WithTracer(tracer))

	// set fallbacks
	fallbacks := make([]*pgconn.FallbackConfig, a.PostgresPost.FallbacksCount)
	for i := range fallbacks {
		fallbacks[i] = &pgconn.FallbackConfig{
			Host: a.PostgresPost.ReadHost,
			Port: a.PostgresPost.Port,
		}
	}
	parsedConfig.ConnConfig.Config.Fallbacks = fallbacks

	pool, err := pgxpool.NewWithConfig(ctx, parsedConfig)
	if err != nil {
		return nil, errcode.New(err)
	}
	return pool, nil
}
