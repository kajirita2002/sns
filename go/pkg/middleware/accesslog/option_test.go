package accesslog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	avro "github.com/abema/abema-log-schema/go/accesslog"
)

type noopWriter struct{}

func (*noopWriter) Write(context.Context, AvroAccessLogSchema) error { return nil }

type noopRoutePatterner struct{}

func (*noopRoutePatterner) Pattern(context.Context) string { return "" }

func TestNewAccessLog(t *testing.T) {
	t.Parallel()
	writer := &noopWriter{}
	patterner := &noopRoutePatterner{}
	tests := []struct {
		name   string
		w      Writer
		r      RoutePatterner
		ntp    int
		opts   []Option
		assert func(t *testing.T, got *AccessLog)
	}{
		{
			name: "initialize AccessLog",
			w:    &noopWriter{},
			r:    &noopRoutePatterner{},
			ntp:  1,
			assert: func(t *testing.T, got *AccessLog) {
				t.Helper()
				assert.Equal(t, writer, got.writer)
				assert.Equal(t, patterner, got.route)
				assert.Equal(t, 1, got.numTrustedProxy)
				assert.Empty(t, got.hook)
			},
		},
		{
			name: "initialize AccessLog with hook",
			w:    &noopWriter{},
			r:    &noopRoutePatterner{},
			ntp:  1,
			opts: []Option{
				WithHook(func(_ context.Context, l *AvroAccessLog) AvroAccessLogSchema {
					custom := NewCustomAccessLog(l)
					custom.AdditionalField = avro.UnionNullString{String: "custom", UnionType: avro.UnionNullStringTypeEnumString}
					return custom
				}),
			},
			assert: func(t *testing.T, got *AccessLog) {
				t.Helper()
				assert.Equal(t, writer, got.writer)
				assert.Equal(t, patterner, got.route)
				assert.Equal(t, 1, got.numTrustedProxy)
				assert.NotEmpty(t, got.hook)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := NewAccessLog(tt.w, tt.r, tt.ntp, tt.opts...)
			tt.assert(t, got)
		})
	}
}
