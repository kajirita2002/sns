//go:build integration

package pubsub

import (
	"context"
	"strconv"
	"testing"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPublisher(t *testing.T) { //nolint:paralleltest
	type args struct {
		projectID string
		topic     string
		opts      []PublishOption
	}
	type want struct {
		Retry int
	}
	tests := []struct {
		name    string
		args    args
		want    want
		wantErr error
	}{
		{
			name: "success",
			args: args{
				projectID: testProjectID,
				topic:     testTopicID,
			},
			want: want{
				Retry: 3,
			},
			wantErr: nil,
		},
	}
	for _, tt := range tests { ///nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPublisher(context.Background(), tt.args.projectID, testServiceName, tt.args.topic, tt.args.opts...)
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want.Retry, got.opts.Retry)
		})
	}
}

func Test_publisher_Publish(t *testing.T) { //nolint:paralleltest
	ctx := context.Background()

	p, err := NewPublisher(ctx, testProjectID, testServiceName, testTopicID)
	require.NoError(t, err)
	cli, err := NewClient(ctx, testProjectID)
	require.NoError(t, err)

	type args struct {
		data  []byte
		attrs Attributes
	}
	type want struct {
		data  []byte
		attrs map[string]string
	}
	tests := []struct {
		name    string
		args    args
		want    want
		wantErr error
	}{
		{
			name: "success",
			args: args{
				data:  []byte("test"),
				attrs: Attributes{"test": "test"},
			},
			want: want{
				data: []byte("test"),
				attrs: map[string]string{
					"test": "test",
				},
			},
			wantErr: nil,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			msg := PublishMessage{
				Data:       tt.args.data,
				Attributes: tt.args.attrs,
			}
			err := p.Publish(ctx, msg)
			require.NoError(t, err)
			defer p.Stop()

			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer cancel()
			//nolint:contextcheck
			err = cli.Subscription(testSubscriptionID).Receive(ctx, func(_ context.Context, msg *pubsub.Message) {
				assert.Equal(t, tt.want.data, msg.Data)
				assert.Equal(t, tt.want.attrs, msg.Attributes)
				msg.Ack()
			})
			require.NoError(t, err)
		})
	}
}

func Test_publisher_PublishAsync(t *testing.T) { //nolint:paralleltest
	ctx := context.Background()
	p, err := NewPublisher(ctx, testProjectID, testServiceName, testTopicID)
	require.NoError(t, err)
	cli, err := NewClient(ctx, testProjectID)
	require.NoError(t, err)

	type args struct {
		data  []byte
		attrs Attributes
	}
	type want struct {
		data  []byte
		attrs map[string]string
	}
	tests := []struct {
		name    string
		args    args
		want    want
		wantErr error
	}{
		{
			name: "success",
			args: args{
				data:  []byte("test"),
				attrs: Attributes{"test": "test"},
			},
			want: want{
				data: []byte("test"),
				attrs: map[string]string{
					"test": "test",
				},
			},
			wantErr: nil,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			msg := PublishMessage{
				Data:       tt.args.data,
				Attributes: tt.args.attrs,
			}
			result, err := p.PublishAsync(ctx, msg)
			require.NoError(t, err)
			defer p.Stop()

			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer cancel()

			select {
			case <-result.Ready():
				serverID, err := result.Get(ctx) //nolint:contextcheck
				require.NoError(t, err)
				num, err := strconv.Atoi(serverID)
				require.NoError(t, err)
				assert.GreaterOrEqual(t, num, 1)
			case <-ctx.Done():
				t.Fatal("timeout")
			}
			//nolint:contextcheck
			err = cli.Subscription(testSubscriptionID).Receive(ctx, func(_ context.Context, msg *pubsub.Message) {
				assert.Equal(t, tt.want.data, msg.Data)
				assert.Equal(t, tt.want.attrs, msg.Attributes)
				msg.Ack()
			})
			require.NoError(t, err)
		})
	}
}
