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

func (a *App) newPostgresWritePool(ctx context.Context, tracer trace.Tracer) (*pgxpool.Pool, error) {
	if a.Postgres == nil {
		return nil, errcode.NewInternal("server: Postgres config is required")
	}
	connString := "postgres://" + a.Postgres.User + ":" + a.Postgres.Password + "@" + a.Postgres.WriteHost + ":" + strconv.FormatUint(uint64(a.Postgres.Port), 10) + "/" + a.Postgres.Database
	parsedConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errcode.New(err)
	}

	parsedConfig.MaxConnLifetime = a.Postgres.MaxConnLifetime
	parsedConfig.MaxConnLifetimeJitter = a.Postgres.MaxConnLifetimeJitter
	parsedConfig.MaxConnIdleTime = a.Postgres.MaxConnIdleTime
	parsedConfig.MaxConns = a.Postgres.WriteMaxConns
	parsedConfig.MinConns = a.Postgres.WriteMinConns
	parsedConfig.HealthCheckPeriod = a.Postgres.HealthCheckPeriod
	parsedConfig.ConnConfig.ConnectTimeout = a.Postgres.ConnectTimeout
	parsedConfig.ConnConfig.Tracer = tracepostgres.NewPgxTracer(tracepostgres.WithTracer(tracer))

	fallbacks := make([]*pgconn.FallbackConfig, a.Postgres.FallbacksCount)
	for i := range fallbacks {
		fallbacks[i] = &pgconn.FallbackConfig{
			Host: a.Postgres.WriteHost,
			Port: a.Postgres.Port,
		}
	}
	parsedConfig.ConnConfig.Config.Fallbacks = fallbacks

	pool, err := pgxpool.NewWithConfig(ctx, parsedConfig)
	if err != nil {
		return nil, errcode.New(err)
	}
	return pool, nil
}

func (a *App) newPostgresReadPool(ctx context.Context, tracer trace.Tracer) (*pgxpool.Pool, error) {
	if a.Postgres == nil {
		return nil, errcode.NewInternal("server: Postgres config is required")
	}
	connString := "postgres://" + a.Postgres.ViewerUser + ":" + a.Postgres.ViewerPassword + "@" + a.Postgres.ReadHost + ":" + strconv.FormatUint(uint64(a.Postgres.Port), 10) + "/" + a.Postgres.Database
	parsedConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errcode.New(err)
	}

	parsedConfig.MaxConnLifetime = a.Postgres.MaxConnLifetime
	parsedConfig.MaxConnLifetimeJitter = a.Postgres.MaxConnLifetimeJitter
	parsedConfig.MaxConnIdleTime = a.Postgres.MaxConnIdleTime
	parsedConfig.MaxConns = a.Postgres.ReadMaxConns
	parsedConfig.MinConns = a.Postgres.ReadMinConns
	parsedConfig.HealthCheckPeriod = a.Postgres.HealthCheckPeriod
	parsedConfig.ConnConfig.ConnectTimeout = a.Postgres.ConnectTimeout
	parsedConfig.ConnConfig.Tracer = tracepostgres.NewPgxTracer(tracepostgres.WithTracer(tracer))

	fallbacks := make([]*pgconn.FallbackConfig, a.Postgres.FallbacksCount)
	for i := range fallbacks {
		fallbacks[i] = &pgconn.FallbackConfig{
			Host: a.Postgres.ReadHost,
			Port: a.Postgres.Port,
		}
	}
	parsedConfig.ConnConfig.Config.Fallbacks = fallbacks

	pool, err := pgxpool.NewWithConfig(ctx, parsedConfig)
	if err != nil {
		return nil, errcode.New(err)
	}
	return pool, nil
}
