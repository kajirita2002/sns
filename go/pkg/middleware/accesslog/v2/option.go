package v2

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/middleware/accesslog"
)

type Option interface {
	apply(l *AccessLog)
}

type hook func(ctx context.Context, al *AvroAccessLog) accesslog.AvroAccessLogSchema

func (h hook) apply(l *AccessLog) {
	l.hook = h
}

func WithHook(f func(context.Context, *AvroAccessLog) accesslog.AvroAccessLogSchema) Option {
	return hook(f)
}

type IDGenerator func(context.Context) string

func (g IDGenerator) apply(l *AccessLog) {
	l.idGenerator = g
}

func WithIDGenerator(g IDGenerator) Option {
	return g
}
