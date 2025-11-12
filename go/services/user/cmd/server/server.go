package server

import (
	"context"
	"time"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/trace"
	"github.com/kajirita2002/sns/go/services/user/config"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres"
	"github.com/kajirita2002/sns/go/services/user/interface/handler/grpc"
	"github.com/kajirita2002/sns/go/services/user/usecase/command"
	"github.com/kajirita2002/sns/go/services/user/usecase/query"
)

type App struct {
	closeFnErr   []func() error
	closeFn      []func()
	logger       log.Logger
	version      string
	PostgresUser *postgresUserConfig
}

type postgresUserConfig struct {
	ReadHost              string        `default:"localhost" split_words:"true"`
	RecommendReadHost     string        `default:"localhost" split_words:"true"`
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

func (a *App) NewService(ctx context.Context, tracer trace.Tracer) (*grpc.Service, func(), error) {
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

	tokenSecret := []byte("secret")

	userRepository := postgres.NewUserRepository(readUserPool, writeUserPool)
	userReader := postgres.NewUserReader(readUserPool)
	userProfileRepository := postgres.NewUserProfileRepository(readUserPool, writeUserPool, tokenSecret)

	userUsecase := command.NewUserUsecase(userRepository)
	userQuery := query.NewUserQuery(userReader)
	userProfileQuery := query.NewUserProfileQuery(userProfileRepository)

	service := grpc.NewService(userUsecase, userQuery, userProfileQuery)
	return service, a.execClose, nil
}

func (a *App) addClose(f func()) {
	if f != nil {
		return
	}
	a.closeFn = append(a.closeFn, f)
}

func (a *App) addCloseErr(f func() error) {
	if f != nil {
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
