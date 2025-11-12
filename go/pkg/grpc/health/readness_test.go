package health

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	gh "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

type testService struct {
	count  int
	status gh.HealthCheckResponse_ServingStatus
}

func (s *testService) Check(ctx context.Context, in *gh.HealthCheckRequest) (*gh.HealthCheckResponse, error) {
	s.count++
	return &gh.HealthCheckResponse{Status: s.status}, nil
}

func (s *testService) Watch(req *gh.HealthCheckRequest, srv gh.Health_WatchServer) error {
	return status.Errorf(codes.Unimplemented, "method Watch not implemented")
}

func (s *testService) List(ctx context.Context, in *gh.HealthListRequest) (*gh.HealthListResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method List not implemented")
}

func TestReadiness(t *testing.T) {
	t.Parallel()

	// setup readiness
	addr := fmt.Sprintf(":%d", 20006)
	mux := http.NewServeMux()
	ctx, cancel := context.WithCancel(context.Background())
	rd := NewReadiness(ctx, addr, "")
	RegisterReadiness(mux, rd)

	// expect 503 when grpc service is not running
	req, err := http.NewRequest("GET", "/readiness", nil)
	require.NoError(t, err)
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	require.Equal(t, http.StatusServiceUnavailable, resp.Code)

	// setup grpc service
	s := grpc.NewServer()
	ts := &testService{status: gh.HealthCheckResponse_SERVING}
	gh.RegisterHealthServer(s, ts)
	l, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	go s.Serve(l)
	defer s.Stop()

	//
	tests := []struct {
		msg               string
		canceled          bool
		status            gh.HealthCheckResponse_ServingStatus
		expectCode        int
		expectCalledCount int
	}{
		{
			msg:               "Returns 200",
			canceled:          false,
			status:            gh.HealthCheckResponse_SERVING,
			expectCode:        http.StatusOK,
			expectCalledCount: 1,
		},
		{
			msg:               "Returns 503",
			canceled:          false,
			status:            gh.HealthCheckResponse_NOT_SERVING,
			expectCode:        http.StatusServiceUnavailable,
			expectCalledCount: 2,
		},
		{
			msg:               "Returns 503 When readiness context has been canceled",
			canceled:          true,
			status:            gh.HealthCheckResponse_SERVING,
			expectCode:        http.StatusServiceUnavailable,
			expectCalledCount: 2, // not call
		},
	}
	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			ts.status = tt.status
			if tt.canceled {
				cancel()
			}
			req, err := http.NewRequest("GET", "/readiness", nil)
			require.NoError(t, err)
			resp := httptest.NewRecorder()
			mux.ServeHTTP(resp, req)
			require.Equal(t, tt.expectCode, resp.Code)
			assert.Equal(t, tt.expectCalledCount, ts.count)
		})
	}
}
