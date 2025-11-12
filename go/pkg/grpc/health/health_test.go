package health

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	health "google.golang.org/grpc/health/grpc_health_v1"
)

func TestRegister(t *testing.T) {
	t.Parallel()
	addr := ":20005"
	listen, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	srv := grpc.NewServer()
	Register(srv, NewServer(context.Background()))
	go srv.Serve(listen)
	defer srv.Stop()
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	require.NoError(t, err)
	cli := health.NewHealthClient(conn)
	ret, err := cli.Check(context.Background(), &health.HealthCheckRequest{})
	assert.Nil(t, err)
	assert.Equal(t, health.HealthCheckResponse_SERVING, ret.Status)
}

func TestServer_Check(t *testing.T) {
	t.Parallel()
	tests := []struct {
		msg       string
		reqCtx    context.Context
		setup     func() (context.Context, *Server)
		expectRet *health.HealthCheckResponse
		expectErr error
	}{
		{
			msg: "Returns serving when ctx is available",
			setup: func() (context.Context, *Server) {
				return context.Background(), NewServer(context.Background())
			},
			expectRet: &health.HealthCheckResponse{
				Status: health.HealthCheckResponse_SERVING,
			},
			expectErr: nil,
		},
		{
			msg: "Returns not serving when ctx is canceled",
			setup: func() (context.Context, *Server) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return context.Background(), NewServer(ctx)
			},
			expectRet: &health.HealthCheckResponse{
				Status: health.HealthCheckResponse_NOT_SERVING,
			},
			expectErr: nil,
		},
		{
			msg: "Returns error when request ctx is canceled",
			setup: func() (context.Context, *Server) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, NewServer(context.Background())
			},
			expectRet: nil,
			expectErr: context.Canceled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			ctx, srv := tt.setup()
			ret, err := srv.Check(ctx, &health.HealthCheckRequest{})
			assert.True(t, errors.Is(err, tt.expectErr), "want: %v\ngot: %v", tt.expectErr, err)
			assert.Equal(t, tt.expectRet, ret)
		})
	}
}
