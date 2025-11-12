package errorreport

import (
	"context"
	"net/http"
)

type Reporter interface {
	Report(ctx context.Context, err error, opts ...Option) error
}

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

type Event struct {
	Error       error
	Severity    Severity
	HTTPRequest *http.Request
	ContextName string
	UserID      string
	Metadata    map[string]map[string]any
}

type Option func(*Event)

func WithHTTPRequest(req *http.Request) Option {
	return func(e *Event) {
		e.HTTPRequest = req
	}
}

func WithUserID(userID string) Option {
	return func(e *Event) {
		e.UserID = userID
	}
}

func WithMetadata(category string, metadata map[string]any) Option {
	return func(e *Event) {
		if e.Metadata == nil {
			e.Metadata = map[string]map[string]any{
				category: metadata,
			}
			return
		}
		e.Metadata[category] = metadata
	}
}

func WithSeverityInfo() Option {
	return func(e *Event) {
		e.Severity = SeverityInfo
	}
}

func WithSeverityWarning() Option {
	return func(e *Event) {
		e.Severity = SeverityWarning
	}
}

func WithSeverityError() Option {
	return func(e *Event) {
		e.Severity = SeverityError
	}
}

func WithContextName(name string) Option {
	return func(e *Event) {
		e.ContextName = name
	}
}

func NewEvent(err error, opts ...Option) *Event {
	e := &Event{
		Error:    err,
		Severity: SeverityError,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}
