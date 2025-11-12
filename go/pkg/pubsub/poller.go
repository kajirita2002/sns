package pubsub

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/pubsub"

	"github.com/kajirita2002/sns/go/pkg/metric/metricpubsub"
)

type pollOptions struct {
	handler                     func(context.Context, string, []byte, Attributes) bool
	maxOutstandingMessages      int
	maxExtension                time.Duration
	synchronous                 bool
	numGoroutines               int
	disableOpenTelemetryTracing bool
}

// PollOption configures how we polls from queue.
type PollOption func(opts *pollOptions)

// WithHandler returns a PollOption which sets a handler for message handling.
func WithHandler(h func(ctx context.Context, id string, data []byte, attrs Attributes) bool) PollOption {
	return func(o *pollOptions) {
		o.handler = h
	}
}

// WithMaxOutstandingMessages returns a PollOption which sets MaxOutstandingMessages.
// MaxOutstandingMessages is the maximum number of unprocessed messages
// (unacknowledged but not yet expired). If MaxOutstandingMessages is 0, it
// will be treated as if it were DefaultReceiveSettings.MaxOutstandingMessages.
// If the value is negative, then there will be no limit on the number of
// unprocessed messages.
func WithMaxOutstandingMessages(num int) PollOption {
	return func(o *pollOptions) {
		o.maxOutstandingMessages = num
	}
}

// WithMaxExtension returns a PollOption that limits how long acks deadlines are extended for.
func WithMaxExtension(duration time.Duration) PollOption {
	return func(o *pollOptions) {
		o.maxExtension = duration
	}
}

// WithSynchronous returns a PollOption which sets a synchronous flag.
// If Synchronous is true, then no more than MaxOutstandingMessages will be in
// memory at one time. (In contrast, when Synchronous is false, more than
// MaxOutstandingMessages may have been received from the service and in memory
// before being processed.) MaxOutstandingBytes still refers to the total bytes
// processed, rather than in memory. NumGoroutines is ignored.
// The default is false.
func WithSynchronous() PollOption {
	return func(o *pollOptions) {
		o.synchronous = true
	}
}

// WithNumGoroutines returns a PollOption which sets NumGoroutines.
// NumGoroutines is the number of goroutines Receive will spawn to pull
// messages concurrently. If NumGoroutines is less than 1, it will be treated
// as if it were DefaultReceiveSettings.NumGoroutines.
//
// NumGoroutines does not limit the number of messages that can be processed
// concurrently. Even with one goroutine, many messages might be processed at
// once, because that goroutine may continually receive messages and invoke the
// function passed to Receive on them. To limit the number of messages being
// processed concurrently, set MaxOutstandingMessages.
func WithNumGoroutines(num int) PollOption {
	return func(o *pollOptions) {
		o.numGoroutines = num
	}
}

// WithoutPollerTracing returns a PollOption which sets a flag to disable OpenTelemetry tracing.
func WithoutPollerTracing() PollOption {
	return func(o *pollOptions) {
		o.disableOpenTelemetryTracing = true
	}
}

// poller polls messages from orion-callback subscription, and then handles them.
type poller struct {
	client      *pubsub.Client
	sub         *pubsub.Subscription
	cancel      context.CancelFunc
	done        chan struct{}
	serviceName string
	opts        pollOptions
}

// This statement guarantees that *Poller satisfies the Subscriber interface.
var _ Subscriber = (*poller)(nil)

// NewPoller creates a new poller which satisfies Subscriber interface.
func NewPoller(ctx context.Context, projectID, serviceName, subscription string, opts ...PollOption) (*poller, error) { //nolint:revive
	p := &poller{
		done:        make(chan struct{}, 1),
		serviceName: serviceName,
	}
	for _, opt := range opts {
		opt(&p.opts)
	}
	if p.opts.handler == nil {
		// set drain handler
		p.opts.handler = func(context.Context, string, []byte, Attributes) bool { return true }
	}

	clientOptions := make([]ClientOption, 0, 1)
	if p.opts.disableOpenTelemetryTracing {
		clientOptions = append(clientOptions, WithDisableOpenTelemetryTracing())
	}
	client, err := NewClient(ctx, projectID, clientOptions...)
	if err != nil {
		return nil, err
	}
	sub := client.Subscription(subscription)
	p.client = client
	p.sub = sub

	// set subscription options
	if p.opts.maxOutstandingMessages != 0 {
		p.sub.ReceiveSettings.MaxOutstandingMessages = p.opts.maxOutstandingMessages
	}
	if p.opts.maxExtension != 0 {
		p.sub.ReceiveSettings.MaxExtension = p.opts.maxExtension
	}
	if p.opts.synchronous {
		p.sub.ReceiveSettings.Synchronous = p.opts.synchronous
	}
	if p.opts.numGoroutines != 0 {
		p.sub.ReceiveSettings.NumGoroutines = p.opts.numGoroutines
	}

	return p, nil
}

// Run starts polling messages from orion-callback subscription.
func (p *poller) Run(ctx context.Context) error {
	ctx2, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	defer func() {
		p.done <- struct{}{}
	}()
	// This blocks until ctx is done, or the service returns a non-retryable error.
	err := p.sub.Receive(ctx2, func(ctx context.Context, m *pubsub.Message) {
		metricpubsub.MessagesReceived(p.serviceName, p.sub.ID(), 1)
		ack := p.opts.handler(ctx, m.ID, m.Data, m.Attributes)
		if ack {
			m.Ack()
		} else {
			m.Nack()
			metricpubsub.MessagesUnacknowledged(p.serviceName, p.sub.ID(), 1)
		}
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// Stop polling.
func (p *poller) Stop() error {
	p.cancel()
	// wait for terminating poller gracefully.
	<-p.done
	return p.client.Close()
}
