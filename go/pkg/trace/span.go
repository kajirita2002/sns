package trace

const (
	SpanStatusOK = iota
	SpanStatusError
	SpanStatusUnset
)

type SpanStatusCode uint32

type Span interface {
	SetName(name string)
	SetAttributes(attrs ...Attribute)
	SetError(err error)
	SetStatus(code SpanStatusCode, description string)
	AddEvent(name string, opts ...EventOption)
	RecordError(err error, opts ...EventOption)
	End(opts ...SpanEndOption)
}

// Optional configuration for starting a span.
type SpanStartConfig struct {
	attributes []Attribute
	newRoot    bool
}

type SpanStartOption func(c *SpanStartConfig)

func makeSpanStartConfig(opts ...SpanStartOption) *SpanStartConfig {
	cfg := &SpanStartConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

func WithNewRoot() SpanStartOption {
	return func(c *SpanStartConfig) {
		c.newRoot = true
	}
}

func WithAttributes(as ...Attribute) SpanStartOption {
	return func(c *SpanStartConfig) {
		c.attributes = append(c.attributes, as...)
	}
}

// Optional configuration for ending a span.
type SpanEndConfig struct {
	err error
}

type SpanEndOption func(c *SpanEndConfig)

func WithError(err error) SpanEndOption {
	return func(c *SpanEndConfig) {
		c.err = err
	}
}

func makeSpanEndConfig(opts ...SpanEndOption) *SpanEndConfig {
	cfg := &SpanEndConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// EventOption is an option for adding events to a span.
type EventOption func(c *EventConfig)

// EventConfig contains options for adding events.
type EventConfig struct {
	attributes []Attribute
	stackTrace bool
}

// WithEventAttributes adds attributes to an event.
func WithEventAttributes(attrs ...Attribute) EventOption {
	return func(c *EventConfig) {
		c.attributes = append(c.attributes, attrs...)
	}
}

// WithStackTrace enables or disables stack trace recording for the event.
func WithStackTrace() EventOption {
	return func(c *EventConfig) {
		c.stackTrace = true
	}
}

func makeEventConfig(opts ...EventOption) *EventConfig {
	cfg := &EventConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}
