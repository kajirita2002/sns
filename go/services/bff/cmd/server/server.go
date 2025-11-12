package server

import (
	"context"
	"time"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/services/bff/config"
	"github.com/kajirita2002/sns/go/services/bff/interface/resolver"
	"github.com/kajirita2002/sns/go/services/bff/usecase"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

type App struct {
	logger               log.Logger
	version              string
	closeFn              []func() error
	GRPCKeepAliveTime    time.Duration `default:"30s" split_words:"true"`
	GRPCKeepAliveTimeout time.Duration `default:"20s" split_words:"true"`
	PostServiceAddr      string        `default:"localhost:50051" split_words:"true"`
	UserServiceAddr      string        `default:"localhost:50052" split_words:"true"`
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

func (a *App) NewService() (*resolver.Resolver, func(), error) {
	postConn, err := a.newGrpcClientConn("post", a.PostServiceAddr)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	userConn, err := a.newGrpcClientConn("user", a.UserServiceAddr)
	if err != nil {
		return nil, a.execClose, errcode.New(err)
	}
	userClient := usergrpc.NewUserServiceClient(userConn)
	userRepository := repository.NewUserRepository(userClient, nil)
	userUsecase := usecase.NewUserUsecase(userRepository)
	postClient := postgrpc.NewPostServiceClient(postConn)
	postUsecase := usecase.NewPostUsecase(postClient)

	return resolver.NewResolver(userUsecase, postUsecase), a.execClose, nil
}

func (a *App) addClose(f func() error) {
	if f == nil {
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
		a.close(a.closeFn[i])
	}
}
