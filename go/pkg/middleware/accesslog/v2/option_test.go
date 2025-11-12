package v2

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	avro "github.com/kajirita2002/sns/go/pkg/log-schema/v2/accesslog"
	"github.com/kajirita2002/sns/go/pkg/middleware/accesslog"
)

type noopRoutePatterner struct{}

func (*noopRoutePatterner) Pattern(context.Context) string { return "" }

func TestNewAccessLog(t *testing.T) {
	t.Parallel()
	writer := accesslog.NoopWriter{}
	patterner := &noopRoutePatterner{}
	tests := []struct {
		name   string
		w      accesslog.Writer
		r      accesslog.RoutePatterner
		ntp    int
		opts   []Option
		assert func(t *testing.T, got *AccessLog)
	}{
		{
			name: "initialize AccessLog",
			w:    accesslog.NoopWriter{},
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
			w:    accesslog.NoopWriter{},
			r:    &noopRoutePatterner{},
			ntp:  1,
			opts: []Option{
				WithHook(func(_ context.Context, l *AvroAccessLog) accesslog.AvroAccessLogSchema {
					custom := NewCustomAccessLog(l)
					custom.AdditionalField = &avro.UnionNullString{
						String:    "custom",
						UnionType: avro.UnionNullStringTypeEnumString,
					}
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
		{
			name: "initialize AccessLog with id generator",
			w:    accesslog.NoopWriter{},
			r:    &noopRoutePatterner{},
			ntp:  1,
			opts: []Option{
				WithIDGenerator(func(context.Context) string { return "xxx" }),
			},
			assert: func(t *testing.T, got *AccessLog) {
				t.Helper()
				assert.Equal(t, writer, got.writer)
				assert.Equal(t, patterner, got.route)
				assert.Equal(t, 1, got.numTrustedProxy)
				assert.Equal(t, "xxx", got.idGenerator(context.Background()))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := NewAccessLog(tt.w, tt.r, tt.ntp, tt.opts...)
			tt.assert(t, got)
			assert.NotEmpty(t, got.timeNow)
			assert.NotEmpty(t, got.idGenerator)
		})
	}
}
