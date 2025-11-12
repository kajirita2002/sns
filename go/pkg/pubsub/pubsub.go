//go:generate mockgen -destination=./mock/$GOFILE -package=mock_$GOPACKAGE -source=$GOFILE

package pubsub

import (
	"context"

	"cloud.google.com/go/pubsub"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
)

type PublishResult interface {
	Ready() <-chan struct{}
	Get(ctx context.Context) (serverID string, err error)
}

type Attributes map[string]string

type Publisher interface {
	Publish(ctx context.Context, msg PublishMessage) error
	PublishAsync(ctx context.Context, msg PublishMessage) (PublishResult, error)
	Stop()
}

type Subscriber interface {
	Run(ctx context.Context) error
	Stop() error
}

const (
	pubsubClientMaxSendMessageSize    = 10 * 1024 * 1024
	pubsubClientMaxReceiveMessageSize = 10 * 1024 * 1024
)

type clientOptions struct {
	EnableOpenTelemetryTracing bool
}

type ClientOption func(*clientOptions)

// WithDisableOpenTelemetryTracing disables OpenTelemetry tracing
func WithDisableOpenTelemetryTracing() ClientOption {
	return func(o *clientOptions) {
		o.EnableOpenTelemetryTracing = false
	}
}

// NewClient creates a new pubsub.Client
func NewClient(ctx context.Context, projectID string, opts ...ClientOption) (*pubsub.Client, error) {
	cfg := &clientOptions{
		EnableOpenTelemetryTracing: true,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	return pubsub.NewClientWithConfig(
		ctx,
		projectID,
		&pubsub.ClientConfig{
			EnableOpenTelemetryTracing: cfg.EnableOpenTelemetryTracing,
		},
		option.WithGRPCDialOption(
			grpc.WithDefaultCallOptions(
				grpc.MaxCallRecvMsgSize(pubsubClientMaxReceiveMessageSize),
				grpc.MaxCallSendMsgSize(pubsubClientMaxSendMessageSize),
			),
		))
}
