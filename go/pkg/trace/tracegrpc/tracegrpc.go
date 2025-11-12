package tracegrpc

import (
	"google.golang.org/grpc/codes"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

type options struct {
	tracer        trace.Tracer
	nonErrorCodes map[codes.Code]struct{}
}

type Option func(*options)

func newDefaultOption() *options {
	return &options{
		tracer:        trace.GetGlobalTracer(),
		nonErrorCodes: make(map[codes.Code]struct{}),
	}
}

// WithTracer sets the tracer to be used for tracing.
func WithTracer(tracer trace.Tracer) Option {
	return func(o *options) {
		o.tracer = tracer
	}
}

func NonErrorCode(cs ...codes.Code) Option {
	return func(o *options) {
		o.nonErrorCodes = make(map[codes.Code]struct{}, len(cs))
		for _, c := range cs {
			o.nonErrorCodes[c] = struct{}{}
		}
	}
}
