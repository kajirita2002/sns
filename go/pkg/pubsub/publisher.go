package pubsub

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/pubsub"

	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/metric/metricpubsub"
)

type publishOptions struct {
	// Publish a batch when it has this many messages. The maximum is MaxPublishRequestCount.
	FlushSize int
	// The maximum time that the client will attempt to publish a bundle of messages.
	Timeout time.Duration
	// Publish a non-empty batch after this delay has passed.
	Delay time.Duration
	Retry int
	// DisableOpenTelemetryTracing disables OpenTelemetry tracing for the client.
	DisableOpenTelemetryTracing bool
}

// PublishOption is optional variables for publisher.
type PublishOption func(opts *publishOptions)

// WithFlushSize returns a PublishOption which sets flushsize.
func WithFlushSize(flushSize int) PublishOption {
	return func(o *publishOptions) {
		o.FlushSize = flushSize
	}
}

// WithTimeout returns a PublishOption which sets timeout.
func WithTimeout(timeout time.Duration) PublishOption {
	return func(o *publishOptions) {
		o.Timeout = timeout
	}
}

// WithDelay returns a PublishOption which sets delay threshold.
func WithDelay(delay time.Duration) PublishOption {
	return func(o *publishOptions) {
		o.Delay = delay
	}
}

// WithRetry returns a PublishOption which sets retry.
func WithRetry(retry int) PublishOption {
	return func(o *publishOptions) {
		o.Retry = retry
	}
}

// WithoutPublisherTracing returns a PublishOption which disables OpenTelemetry tracing.
func WithoutPublisherTracing() PublishOption {
	return func(o *publishOptions) {
		o.DisableOpenTelemetryTracing = true
	}
}

// publisher publish pubsub message.
type publisher struct {
	cli         *pubsub.Client
	topic       *pubsub.Topic
	opts        publishOptions
	closed      bool
	serviceName string
	logger      log.Logger
}

// This statement guarantees that *publisher satisfies the Publisher interface.
var _ Publisher = (*publisher)(nil)

// NewPublisher creates message publisher which sends
// binaries to pubsub.
// The publisher satisfies Publisher interface.
func NewPublisher(ctx context.Context, projectID, serviceName, topic string, opts ...PublishOption) (*publisher, error) { //nolint:revive
	p := &publisher{
		serviceName: serviceName,
		logger:      log.New(),
	}
	for _, opt := range opts {
		opt(&p.opts)
	}
	if p.opts.Retry == 0 {
		p.opts.Retry = 3
	}

	clientOptions := make([]ClientOption, 0, 1)
	if p.opts.DisableOpenTelemetryTracing {
		clientOptions = append(clientOptions, WithDisableOpenTelemetryTracing())
	}
	cli, err := NewClient(ctx, projectID, clientOptions...)
	if err != nil {
		return nil, err
	}
	p.cli = cli
	p.topic = cli.Topic(topic)

	// set topic options
	if p.opts.FlushSize != 0 {
		p.topic.PublishSettings.CountThreshold = p.opts.FlushSize
	}
	if p.opts.Timeout != 0 {
		p.topic.PublishSettings.Timeout = p.opts.Timeout
	}
	if p.opts.Delay != 0 {
		p.topic.PublishSettings.DelayThreshold = p.opts.Delay
	}

	return p, nil
}

// Stop publisher.
func (p *publisher) Stop() {
	p.closed = true
	p.topic.Stop()
}

type PublishMessage struct {
	Data        []byte
	Attributes  map[string]string
	OrderingKey string
}

// Publish publishes the message. This method blocks until the message has been sent.
func (p *publisher) Publish(ctx context.Context, msg PublishMessage) error {
	if p.closed {
		return errors.New("publisher has been already closed") //nolint:goerr113
	}
	pmsg := &pubsub.Message{
		Data:        msg.Data,
		Attributes:  msg.Attributes,
		OrderingKey: msg.OrderingKey,
	}
	retry := p.opts.Retry
	for retry >= 0 {
		_, err := p.publish(ctx, pmsg)
		if err == nil {
			break
		}
		if retry > 0 {
			p.logger.Error(ctx, "publish to topic has been failed. retry after a second", log.Error(err))
			// 1 sec sleep to retry
			time.Sleep(time.Second)
		} else {
			p.logger.Error(ctx, "publish to topic has been failed", log.Error(err))
			metricpubsub.MessagesDropped(p.serviceName, p.topic.ID(), 1)
		}
		retry--
	}

	return nil
}

// PublishAsync publishes the message. This method doesn't block.
// When enough messages have accumulated, or enough time has elapsed,
// the batch of messages is sent to the Pub/Sub service.
func (p *publisher) PublishAsync(ctx context.Context, msg PublishMessage) (PublishResult, error) {
	if p.closed {
		return nil, errors.New("publisher has been already closed") //nolint:goerr113
	}
	pmsg := &pubsub.Message{
		Data:        msg.Data,
		Attributes:  msg.Attributes,
		OrderingKey: msg.OrderingKey,
	}
	res := p.topic.Publish(ctx, pmsg)

	go func() {
		// PublishResult.Get blocks until the message has been sent to the service.
		// PublishResult.Get can be called multiple times.
		serverID, err := res.Get(context.Background()) //nolint:contextcheck
		if err != nil {
			metricpubsub.MessagesDropped(p.serviceName, p.topic.ID(), 1)
			p.logger.Error(ctx, "publish to topic has been failed", log.String("serverID", serverID), log.Error(err))
		} else {
			metricpubsub.MessagesSent(p.serviceName, p.topic.ID(), 1)
		}
	}()

	return res, nil
}

func (p *publisher) publish(ctx context.Context, msg *pubsub.Message) (string, error) {
	// Publish queues the message for publishing and returns immediately. When enough messages have accumulated, or enough time has elapsed, the batch of messages is sent to the Pub/Sub service.
	// Publish returns a PublishResult, which behaves like a future: its Get method blocks until the message has been sent to the service.
	// The context isn't used.
	res := p.topic.Publish(ctx, msg)
	metricpubsub.MessagesSent(p.serviceName, p.topic.ID(), 1)
	return res.Get(ctx)
}
