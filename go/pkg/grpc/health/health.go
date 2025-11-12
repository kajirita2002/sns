package health

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	health "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// Register health handler
func Register(s *grpc.Server, srv health.HealthServer) {
	health.RegisterHealthServer(s, srv)
}

// Server is an implementation of a health server.
type Server struct {
	ctx context.Context
}

// NewServer creates a new server for checking the health of grpc server until ctx is canceled.
func NewServer(ctx context.Context) *Server {
	return &Server{ctx: ctx}
}

// Check returns serving status until h.ctx is canceled.
func (h *Server) Check(ctx context.Context, in *health.HealthCheckRequest) (*health.HealthCheckResponse, error) {
	st := health.HealthCheckResponse_SERVING
	select {
	case <-h.ctx.Done():
		st = health.HealthCheckResponse_NOT_SERVING
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	return &health.HealthCheckResponse{
		Status: st,
	}, nil
}

// Watch returns Unimplemented code.
func (h *Server) Watch(*health.HealthCheckRequest, health.Health_WatchServer) error {
	return status.Error(codes.Unimplemented, "Watching is not supported")
}

func (h *Server) List(ctx context.Context, in *health.HealthListRequest) (*health.HealthListResponse, error) {
	return nil, status.Error(codes.Unimplemented, "List is not supported")
}
