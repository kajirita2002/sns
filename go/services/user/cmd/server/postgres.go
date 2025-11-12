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

func (a *App) newPostgresUserWritePool(ctx context.Context, tracer trace.Tracer) (*pgxpool.Pool, error) {
	if a.PostgresUser == nil {
		return nil, errcode.NewInternal("server: PostgresUser is required")
	}
	connString := "postgres://" + a.PostgresUser.User + ":" + a.PostgresUser.Password + "@" + a.PostgresUser.WriteHost + ":" + strconv.FormatUint(uint64(a.PostgresUser.Port), 10) + "/" + a.PostgresUser.Database
	parsedConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errcode.New(err)
	}

	parsedConfig.MaxConnLifetime = a.PostgresUser.MaxConnLifetime
	parsedConfig.MaxConnLifetimeJitter = a.PostgresUser.MaxConnLifetimeJitter
	parsedConfig.MaxConnIdleTime = a.PostgresUser.MaxConnIdleTime
	parsedConfig.MaxConns = a.PostgresUser.WriteMaxConns
	parsedConfig.MinConns = a.PostgresUser.WriteMinConns
	parsedConfig.HealthCheckPeriod = a.PostgresUser.HealthCheckPeriod
	parsedConfig.ConnConfig.ConnectTimeout = a.PostgresUser.ConnectTimeout
	parsedConfig.ConnConfig.Tracer = tracepostgres.NewPgxTracer(tracepostgres.WithTracer(tracer))

	// set fallbacks
	fallbacks := make([]*pgconn.FallbackConfig, a.PostgresUser.FallbacksCount)
	for i := range fallbacks {
		fallbacks[i] = &pgconn.FallbackConfig{
			Host: a.PostgresUser.WriteHost,
			Port: a.PostgresUser.Port,
		}
	}
	parsedConfig.ConnConfig.Config.Fallbacks = fallbacks

	pool, err := pgxpool.NewWithConfig(ctx, parsedConfig)
	if err != nil {
		return nil, errcode.New(err)
	}
	return pool, nil
}

func (a *App) newPostgresUserReadPool(ctx context.Context, tracer trace.Tracer) (*pgxpool.Pool, error) {
	if a.PostgresUser == nil {
		return nil, errcode.NewInternal("server: PostgresUser is required")
	}
	connString := "postgres://" + a.PostgresUser.ViewerUser + ":" + a.PostgresUser.ViewerPassword + "@" + a.PostgresUser.ReadHost + ":" + strconv.FormatUint(uint64(a.PostgresUser.Port), 10) + "/" + a.PostgresUser.Database
	parsedConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errcode.New(err)
	}

	parsedConfig.MaxConnLifetime = a.PostgresUser.MaxConnLifetime
	parsedConfig.MaxConnLifetimeJitter = a.PostgresUser.MaxConnLifetimeJitter
	parsedConfig.MaxConnIdleTime = a.PostgresUser.MaxConnIdleTime
	parsedConfig.MaxConns = a.PostgresUser.ReadMaxConns
	parsedConfig.MinConns = a.PostgresUser.ReadMinConns
	parsedConfig.HealthCheckPeriod = a.PostgresUser.HealthCheckPeriod
	parsedConfig.ConnConfig.ConnectTimeout = a.PostgresUser.ConnectTimeout
	parsedConfig.ConnConfig.Tracer = tracepostgres.NewPgxTracer(tracepostgres.WithTracer(tracer))

	// set fallbacks
	fallbacks := make([]*pgconn.FallbackConfig, a.PostgresUser.FallbacksCount)
	for i := range fallbacks {
		fallbacks[i] = &pgconn.FallbackConfig{
			Host: a.PostgresUser.ReadHost,
			Port: a.PostgresUser.Port,
		}
	}
	parsedConfig.ConnConfig.Config.Fallbacks = fallbacks

	pool, err := pgxpool.NewWithConfig(ctx, parsedConfig)
	if err != nil {
		return nil, errcode.New(err)
	}
	return pool, nil
}
