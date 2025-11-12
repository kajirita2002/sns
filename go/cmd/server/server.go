package server

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/kajirita2002/sns/go/config"
	"github.com/kajirita2002/sns/go/pkg/buildstamp"
	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/profile"
	"github.com/kajirita2002/sns/go/pkg/recoverable"
	"github.com/kajirita2002/sns/go/pkg/trace"

	"github.com/kajirita2002/sns/go/pkg/errorreport"
	bff "github.com/kajirita2002/sns/go/services/bff/cmd/server"
	post "github.com/kajirita2002/sns/go/services/post/cmd/server"
	user "github.com/kajirita2002/sns/go/services/user/cmd/server"
)

type App struct {
	logger               log.Logger
	reporter             errorreport.Reporter
	Name                 string        `default:"sns" split_words:"true"`
	LogLevel             string        `default:"info" split_words:"true"`
	HealthCheckPattern   string        `default:"/healthz" split_words:"true"`
	HTTPPort             int           `default:"8080" split_words:"true"`
	Port                 int           `default:"8080" split_words:"true"`
	GRPCWaitForReady     bool          `required:"true" split_words:"true"`
	GRPCKeepAliveTime    time.Duration `default:"30s" split_words:"true"`
	GRPCKeepAliveTimeout time.Duration `default:"20s" split_words:"true"`
	GracefulWait         time.Duration `default:"10s" split_words:"true"`
	postApp              *post.App
	userApp              *user.App
	bffApp               *bff.App
}

func NewApp() (*App, error) {
	app := &App{}
	if err := config.Load(app); err != nil {
		return nil, errcode.New(err)
	}
	return app, nil
}

func (a *App) Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// load config
	if err := config.Load(a); err != nil {
		return errcode.New(err)
	}

	a.logger = log.New()

	reporter, err := errorreport.NewReporter(ctx, a.logger)
	if err != nil {
		return errcode.New(err)
	}
	a.reporter = reporter

	profilerStop, err := profile.Start(ctx, a.logger)
	if err != nil {
		a.logger.Error(ctx, "failed to start profiler", log.Error(err))
	}
	defer profilerStop()

	tracer, traceCleanup, err := trace.Start(
		ctx,
		trace.WithCommitHash(buildstamp.BuildCommitHash()),
		trace.WithRepository(buildstamp.BuildRepository()),
	)
	if err != nil {
		return errcode.New(err)
	}
	defer traceCleanup()

	postApp, err := post.NewApp(a.logger)
	if err != nil {
		return errcode.New(err)
	}
	a.postApp = postApp

	userApp, err := user.NewApp(a.logger)
	if err != nil {
		return errcode.New(err)
	}
	a.userApp = userApp

	bffApp, err := bff.NewApp(a.logger)
	if err != nil {
		return errcode.New(err)
	}
	a.bffApp = bffApp

	group := recoverable.NewGroup()
	grpcServer, cleanup, err := a.startGRPCServer(ctx, group, tracer)
	defer cleanup()
	if err != nil {
		return errcode.New(err)
	}
	a.logger.Info(ctx, "starting http server",
		log.Fielder("interaction-config", a),
	)
	// start http server
	httpServer, cleanup, err := a.startHTTPServer(ctx, group)
	defer cleanup()
	if err != nil {
		return errcode.New(err)
	}

	// start http auxiliary server
	auxiliaryHTTPServer := a.startAuxiliaryHTTPServer(ctx, group)

	<-ctx.Done()
	a.shutdown(grpcServer, auxiliaryHTTPServer, httpServer)
	return group.Wait()
}

func (a *App) close(f func() error) {
	err := f()
	if err == nil {
		return
	}
	err = errcode.New(err)
	a.logger.Error(context.Background(), "Failed to close", log.Error(err))
}

func (a *App) shutdown(server *grpc.Server, auxiliaryHTTPServer *http.Server, healthCheck *http.Server) {
	a.logger.Info(context.Background(), "Shutdown...")
	a.close(healthCheck.Close)
	a.close(auxiliaryHTTPServer.Close)
	// wait for propagation of health check
	time.Sleep(a.GracefulWait)
	server.GracefulStop()
}

func (a *App) LogFields() []log.Field {
	return []log.Field{
		log.String("chat_server_name", a.Name),
		log.String("chat_server_log_level", a.LogLevel),
		log.Int("chat_server_port", a.Port),
		log.Int("chat_server_http_port", a.HTTPPort),
		log.String("chat_server_health_check_pattern", a.HealthCheckPattern),
		log.Duration("chat_server_grpc_keep_alive_time", a.GRPCKeepAliveTime),
		log.Duration("chat_server_grpc_keep_alive_timeout", a.GRPCKeepAliveTimeout),
	}
}
