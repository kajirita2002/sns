package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/grpc/health"
	"github.com/kajirita2002/sns/go/pkg/recoverable"
)

func (a *App) startAuxiliaryHTTPServer(ctx context.Context, group *recoverable.Group) *http.Server {
	// register handlers
	mux := http.NewServeMux()
	a.registerReadiness(ctx, mux)
	// a.registerMetrics(mux)
	a.registerHealthCheck(mux)

	// start server
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", a.HTTPPort),
		Handler:           mux,
		ReadHeaderTimeout: 1 * time.Second,
	}
	group.Go(func() error {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return errcode.New(err)
	})
	return server
}

func (a *App) registerReadiness(ctx context.Context, mux *http.ServeMux) {
	ua := a.userAgentFormattedHostService(a.Name)
	addr := fmt.Sprintf(":%d", a.Port)
	readiness := health.NewReadiness(ctx, addr, ua)
	health.RegisterReadiness(mux, readiness)
}

func (a *App) userAgentFormattedHostService(service string) string {
	return "hostservice/" + service
}

func (a *App) registerHealthCheck(mux *http.ServeMux) {
	mux.HandleFunc(a.HealthCheckPattern, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func (a *App) startHTTPServer(ctx context.Context, group *recoverable.Group) (*http.Server, func(), error) {
	const capacityCleanups = 1
	cleanups := newCleanups(capacityCleanups)
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", a.Port),
		Handler:           mux,
		ReadHeaderTimeout: 1 * time.Second,
	}

	// new service
	bff, bffCleanup, err := a.bffApp.NewService()
	if err != nil {
		return nil, bffCleanup, errcode.New(err)
	}
	cleanups.add(bffCleanup)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", a.Port))
	if err != nil {
		return nil, cleanups.exec, errcode.New(err)
	}
	group.Go(func() error {
		return errcode.New(server.Serve(lis))
	})
	return server, cleanups.exec, nil
}
