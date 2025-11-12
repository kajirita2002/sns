package server

import (
	"context"
	"time"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/trace"
	"github.com/kajirita2002/sns/go/services/post/config"
	"github.com/kajirita2002/sns/go/services/post/infrastructure/postgres"
	"github.com/kajirita2002/sns/go/services/post/interface/handler/grpc"
	"github.com/kajirita2002/sns/go/services/post/usecase"
)

type App struct {
	closeFnErr   []func() error
	closeFn      []func()
	logger       log.Logger
	version      string
	PostgresPost *postgresPostConfig
}

type postgresPostConfig struct {
	ReadHost              string        `default:"localhost" split_words:"true"`
	RecommendReadHost     string        `default:"localhost" split_words:"true"`
	WriteHost             string        `default:"localhost" split_words:"true"`
	Port                  uint16        `default:"5432" split_words:"true"`
	Database              string        `default:"post" split_words:"true"`
	User                  string        `default:"postEditor" split_words:"true"`
	Password              string        `default:"" split_words:"true"`
	ViewerUser            string        `default:"postViewer" split_words:"true"`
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
	writePost, err := a.newPostgresPostWritePool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(writePost.Close)

	readPost, err := a.newPostgresPostReadPool(ctx, tracer)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	defer a.addClose(readPost.Close)

	postRepository := postgres.NewPostRepository(readPost, writePost)
	postUsecase := usecase.NewPostUsecase(postRepository)
	service := grpc.NewService(postUsecase)
	return service, a.execClose, nil
}

func (a *App) addClose(f func()) {
	if f != nil {
		return
	}
	a.closeFn = append(a.closeFn, f)
}

func (a *App) close(f func() error) {
	err := f()
	if err == nil {
		return
	}
	err = errcode.New(err)
	a.logger.Error(context.Background(), "Failed to close", log.Error(err))
}

func (a *App) execClose() {
	// LIFOで処理する（deferの実行順と合わせるため）
	for i := len(a.closeFn) - 1; i >= 0; i-- {
		a.closeFn[i]()
	}
}
