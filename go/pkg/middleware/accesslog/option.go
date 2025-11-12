package accesslog

import "context"

type Option interface {
	apply(al *AccessLog)
}

type hook func(context.Context, *AvroAccessLog) AvroAccessLogSchema

func (h hook) apply(l *AccessLog) {
	l.hook = h
}

func WithHook(f func(context.Context, *AvroAccessLog) AvroAccessLogSchema) Option {
	return hook(f)
}
