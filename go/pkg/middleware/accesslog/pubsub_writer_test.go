package accesslog

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	avro "github.com/kajirita2002/sns/go/pkg/log-schema/accesslog"
	"github.com/kajirita2002/sns/go/pkg/pubsub"
	mock_pubsub "github.com/kajirita2002/sns/go/pkg/pubsub/mock"
)

func TestLogPublisher_Write(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	in := &AvroAccessLog{
		Id: avro.UnionNullString{String: "log001", UnionType: avro.UnionNullStringTypeEnumString},
	}
	tests := []struct {
		name     string
		injector func(m *mock_pubsub.MockPublisher)
		in       *AvroAccessLog
		out      error
	}{
		{
			name: "success",
			injector: func(m *mock_pubsub.MockPublisher) {
				var buf bytes.Buffer
				in.Serialize(&buf)
				attr := pubsub.Attributes{"id": "log001", "version": avro.SchemaVersion}
				msg := pubsub.PublishMessage{
					Data:       buf.Bytes(),
					Attributes: attr,
				}
				m.EXPECT().PublishAsync(ctx, msg).Return(nil, nil)
			},
			in: in,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			m := mock_pubsub.NewMockPublisher(ctrl)
			tt.injector(m)

			w := NewPubSubLogWriter(m)
			err := w.Write(ctx, tt.in)
			assert.Equal(t, tt.out, err)
		})
	}
}
