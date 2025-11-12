package grpc

import (
	"context"
	"fmt"
	"math"
	"time"

	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/resolver"
)

const (
	defaultServiceName                  = "unknown"
	defaultDialTimeout                  = 15 * time.Second
	defaultReadBufferSize               = 2 * 1024 * 1024 // 2MiB
	defaultDNSRoundRobinEnable          = false
	defaultKeepaliveTime                = 30 * time.Second
	defaultKeepaliveTimeout             = 10 * time.Second
	defaultKeepalivePermitWithoutStream = false
	defaultBackoffMaxDelay              = 5 * time.Second
	defaultWaitForReady                 = false
)

// ClientConfig is grpc client config.
type ClientConfigParams struct {
	ServiceName                  string
	DialTimeout                  time.Duration
	ReadBufferSize               int
	DNSRoundRobinEnable          bool
	Interceptors                 []grpc.UnaryClientInterceptor
	KeepaliveTime                time.Duration
	KeepaliveTimeout             time.Duration
	KeepalivePermitWithoutStream bool
	BackoffMaxDelay              time.Duration
	AdditionalDialOptions        []grpc.DialOption
	WaitForReady                 bool
}

// NewClientConfig returns grpc client config.
func NewClientConfig() ClientConfigParams {
	return ClientConfigParams{
		ServiceName:                  defaultServiceName,
		DialTimeout:                  defaultDialTimeout,
		ReadBufferSize:               defaultReadBufferSize,
		DNSRoundRobinEnable:          defaultDNSRoundRobinEnable,
		KeepaliveTime:                defaultKeepaliveTime,
		KeepaliveTimeout:             defaultKeepaliveTimeout,
		KeepalivePermitWithoutStream: defaultKeepalivePermitWithoutStream,
		BackoffMaxDelay:              defaultBackoffMaxDelay,
		WaitForReady:                 defaultWaitForReady,
	}
}

func (c ClientConfigParams) DialOptions() []grpc.DialOption {

	dialOpts := []grpc.DialOption{
		grpc.WithInsecure(),
		grpc.WithUserAgent(fmt.Sprintf("hostservice/%s", c.ServiceName)),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(math.MaxInt32),
			grpc.MaxCallSendMsgSize(math.MaxInt32),
			grpc.WaitForReady(c.WaitForReady),
		),
		grpc.WithReadBufferSize(c.ReadBufferSize),
	}
	if c.DNSRoundRobinEnable {
		resolver.SetDefaultScheme("dns")
		dialOpts = append(dialOpts, grpc.WithDefaultServiceConfig(`{"loadBalancingConfig": [{"round_robin":{}}]}`))
	}
	if len(c.Interceptors) > 0 {
		interceptor := grpc_middleware.ChainUnaryClient(c.Interceptors...)
		dialOpts = append(dialOpts, grpc.WithUnaryInterceptor(interceptor))
	}
	if c.KeepaliveTime > 0 {
		dialOpts = append(dialOpts, grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                c.KeepaliveTime,
			Timeout:             c.KeepaliveTimeout,
			PermitWithoutStream: c.KeepalivePermitWithoutStream,
		}))
	}
	// set reconnect backoff.
	bc := backoff.DefaultConfig
	bc.MaxDelay = c.BackoffMaxDelay
	dialOpts = append(dialOpts, grpc.WithConnectParams(grpc.ConnectParams{Backoff: bc}))

	// most options are applied by the last setting. some options are appended.
	// https://github.com/grpc/grpc-go/blob/ea86bf74972b469b49cfbf6ab10258f478358036/clientconn.go#L153-L155
	dialOpts = append(dialOpts, c.AdditionalDialOptions...)
	return dialOpts
}

func (c ClientConfigParams) Context(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.DialTimeout)
}

type ClientConfig interface {
	Context(ctx context.Context) (context.Context, context.CancelFunc)
	DialOptions() []grpc.DialOption
}

// NewClientConn returns grpc client connection.
func NewClientConn(ctx context.Context, addr string, conf ClientConfig) (*grpc.ClientConn, error) {
	ctx, cancel := conf.Context(ctx)
	defer cancel()

	dialOpts := conf.DialOptions()
	return grpc.DialContext(ctx, addr, dialOpts...)
}
