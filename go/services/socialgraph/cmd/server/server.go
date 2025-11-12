package server

import (
	"context"
	"time"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/trace"
	"github.com/kajirita2002/sns/go/pkg/uow"
	"github.com/kajirita2002/sns/go/services/socialgraph/config"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/service"
	socialgraphpostgres "github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres"
	socialgraphgrpc "github.com/kajirita2002/sns/go/services/socialgraph/interface/handler/grpc"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/command"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/query"
	userpostgres "github.com/kajirita2002/sns/go/services/user/infrastructure/postgres"
)

type App struct {
	closeFnErr []func() error
	closeFn    []func()
	logger     log.Logger
	version    string

	Postgres *postgresConfig
}

type postgresConfig struct {
	ReadHost              string        `default:"localhost" split_words:"true"`
	WriteHost             string        `default:"localhost" split_words:"true"`
	Port                  uint16        `default:"5432" split_words:"true"`
	Database              string        `default:"user" split_words:"true"`
	User                  string        `default:"userEditor" split_words:"true"`
	Password              string        `default:"" split_words:"true"`
	ViewerUser            string        `default:"userViewer" split_words:"true"`
	ViewerPassword        string        `default:"" split_words:"true"`
	ConnectTimeout        time.Duration `default:"15s" split_words:"true"`
	MaxConnLifetime       time.Duration `default:"1h" split_words:"true"`
	MaxConnLifetimeJitter time.Duration `default:"10m" split_words:"true"`
	MaxConnIdleTime       time.Duration `default:"30m" split_words:"true"`
	WriteMaxConns         int32         `default:"128" split_words:"true"`
	WriteMinConns         int32         `default:"4" split_words:"true"`
	ReadMaxConns          int32         `default:"128" split_words:"true"`
	ReadMinConns          int32         `default:"32" split_words:"true"`
	HealthCheckPeriod     time.Duration `default:"1s" split_words:"true"`
	FallbacksCount        int           `default:"2" split_words:"true"`
}

func NewApp(logger log.Logger) (*App, error) {
	app := &App{
		logger:  logger,
		version: config.Version(),
	}
	if err := config.Load(app); err != nil {
		return nil, errcode.New(err)
	}
	return app, nil
}

func (a *App) NewService(ctx context.Context, tracer trace.Tracer) (*socialgraphgrpc.Service, func(), error) {
	writePool, err := a.newPostgresWritePool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(writePool.Close)

	readPool, err := a.newPostgresReadPool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(readPool.Close)

	unitOfWork := uow.NewUnitOfWork(writePool)
	tokenSecret := []byte("secret")

	userRepository := userpostgres.NewUserRepository(readPool, writePool)
	followEdgeRepository := socialgraphpostgres.NewFollowEdgeRepository(readPool, writePool)
	followService := service.NewFollowService(followEdgeRepository, userRepository)
	followCommand := command.NewFollowCommandUsecase(followEdgeRepository, userRepository, followService, unitOfWork)

	followerPageReader := socialgraphpostgres.NewFollowerPageReader(readPool, tokenSecret)
	followeePageReader := socialgraphpostgres.NewFolloweePageReader(readPool, tokenSecret)
	followerQuery := query.NewFollowerPageQuery(followerPageReader)
	followeeQuery := query.NewFolloweePageQuery(followeePageReader)

	service := socialgraphgrpc.NewService(followCommand, followerQuery, followeeQuery)
	return service, a.execClose, nil
}

func (a *App) addClose(f func()) {
	if f == nil {
		return
	}
	a.closeFn = append(a.closeFn, f)
}

func (a *App) addCloseErr(f func() error) {
	if f == nil {
		return
	}
	a.closeFnErr = append(a.closeFnErr, f)
}

func (a *App) closeErr(f func() error) {
	err := f()
	if err == nil {
		return
	}
	err = errcode.New(err)
	a.logger.Error(context.Background(), "Failed to close", log.Error(err))
}

func (a *App) execClose() {
	for i := len(a.closeFn) - 1; i >= 0; i-- {
		a.closeFn[i]()
	}
}

func (a *App) execCloseErr() {
	for i := len(a.closeFnErr) - 1; i >= 0; i-- {
		a.closeErr(a.closeFnErr[i])
	}
}
