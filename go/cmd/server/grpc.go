package server

import (
	"context"
	"fmt"
	"math"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"

	"github.com/kajirita2002/sns/go/pkg/metric/metricgrpc"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/errorreport"
	"github.com/kajirita2002/sns/go/pkg/grpc/health"
	"github.com/kajirita2002/sns/go/pkg/grpc/requestidgrpc"
	"github.com/kajirita2002/sns/go/pkg/grpc/trafficrouter"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/recoverable"
	"github.com/kajirita2002/sns/go/pkg/trace"
	"github.com/kajirita2002/sns/go/pkg/trace/tracegrpc"
	"github.com/kajirita2002/sns/go/pkg/uid"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

func (a *App) newGRPCClientConn(host string, tracer trace.Tracer) (*grpc.ClientConn, error) {
	bc := backoff.DefaultConfig
	const backoffMaxDelay = 5 * time.Second
	bc.MaxDelay = backoffMaxDelay
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUserAgent("hostservice/" + a.Name),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: bc,
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(math.MaxInt32),
			grpc.MaxCallSendMsgSize(math.MaxInt32),
			grpc.WaitForReady(a.GRPCWaitForReady),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                a.GRPCKeepAliveTime,
			Timeout:             a.GRPCKeepAliveTimeout,
			PermitWithoutStream: true,
		}),
		grpc.WithChainUnaryInterceptor(
			requestidgrpc.UnaryClientInterceptor(uid.NewGenerator()),
		),
		tracegrpc.ClientStatsHandler(tracegrpc.WithTracer(tracer)),
	}
	return grpc.NewClient(host, opts...)
}

func (a *App) startGRPCServer(
	ctx context.Context,
	group *recoverable.Group,
	tracer trace.Tracer,
) (*grpc.Server, func(), error) {
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			trafficrouter.NewUnaryServerInterceptor(),
			metricgrpc.NewUnaryServerInterceptor(a.Name),
			a.newGrpcInterceptor(),
		),
		grpc.StatsHandler(tracegrpc.ServerStatsHandler(tracegrpc.WithTracer(tracer))),
	)

	const capacityCleanups = 2
	cleanups := newCleanups(capacityCleanups)

	// new service
	post, postCleanup, err := a.postApp.NewService(ctx, tracer)
	cleanups.add(postCleanup)
	if err != nil {
		return nil, cleanups.exec, errcode.New(err)
	}
	user, userCleanup, err := a.userApp.NewService(ctx, tracer)
	cleanups.add(userCleanup)
	if err != nil {
		return nil, cleanups.exec, errcode.New(err)
	}

	// register service
	postgrpc.RegisterPostServiceServer(server, post)
	usergrpc.RegisterUserServiceServer(server, user)
	health.Register(server, health.NewServer(ctx))
	reflection.Register(server)

	// listen
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", a.Port))
	if err != nil {
		return nil, cleanups.exec, errcode.New(err)
	}

	// start
	group.Go(func() error {
		return errcode.New(server.Serve(lis))
	})
	return server, cleanups.exec, nil
}

type cleanups struct {
	funcs []func()
}

func newCleanups(capacity int) *cleanups {
	return &cleanups{funcs: make([]func(), 0, capacity)}
}

func (c *cleanups) add(f func()) {
	c.funcs = append(c.funcs, f)
}

func (c cleanups) exec() {
	// LIFOで処理する
	for i := len(c.funcs) - 1; i >= 0; i-- {
		c.funcs[i]()
	}
}

func (a *App) newGrpcInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (_ any, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = errcode.NewInternal("Panicked %v", r)
			}
			err = errcode.New(err)
			if err == nil || !errcode.IsServerError(err) {
				err = errcode.NewGrpcError(err)
				return
			}

			// logging
			method := a.getGrpcMethodName(info.FullMethod)
			a.logger.Error(ctx, "gRPC server error", log.String("method", method), log.Error(err))

			// report
			md := map[string]any{"Method": method}
			_ = a.reporter.Report(context.Background(), err, errorreport.WithMetadata("grpc", md)) //nolint:contextcheck
			err = errcode.NewGrpcError(err)
		}()
		return handler(ctx, req)
	}
}

func (a *App) getGrpcMethodName(fullMethod string) string {
	fullMethod = strings.TrimPrefix(fullMethod, "/")
	if i := strings.Index(fullMethod, "/"); i >= 0 {
		return fullMethod[i+1:]
	}
	return fullMethod
}
