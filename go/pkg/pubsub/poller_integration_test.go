//go:build integration

package pubsub

import (
	"context"
	"testing"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPoller(t *testing.T) { //nolint:paralleltest
	tests := []struct {
		name        string
		pollOptions []PollOption
		hasErr      bool
	}{
		{
			name:   "returns no error",
			hasErr: false,
		},
		{
			name:        "returns no error when with poll options",
			pollOptions: []PollOption{WithHandler(func(context.Context, string, []byte, Attributes) bool { return true })},
			hasErr:      false,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			ret, err := NewPoller(context.Background(), testProjectID, testServiceName, testSubscriptionID, tt.pollOptions...)
			if tt.hasErr {
				require.Error(t, err)
				require.Nil(t, ret)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, ret)
			assert.True(t, ret.opts.handler(context.Background(), "", nil, nil))
		})
	}
}

func TestPoller_Run(t *testing.T) { //nolint:paralleltest
	recvCh := make(chan *pubsub.Message, 1)
	handler := func(_ context.Context, id string, data []byte, attributes Attributes) bool {
		recvCh <- &pubsub.Message{ID: id, Data: data, Attributes: attributes}
		return true
	}
	p, err := NewPoller(context.Background(), testProjectID, testServiceName, testSubscriptionID, WithHandler(handler))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go p.Run(ctx)
	defer p.Stop()
	_, err = p.client.Topic(testTopicID).Exists(context.Background())
	require.NoError(t, err)
	res := p.client.Topic(testTopicID).Publish(context.Background(), &pubsub.Message{
		Data:       []byte("hoge"),
		Attributes: map[string]string{"key": "value"},
	})

	_, err = res.Get(ctx)
	require.NoError(t, err)

	select {
	case msg := <-recvCh:
		require.NotNil(t, msg)
		assert.NotEmpty(t, msg.ID)
		assert.Equal(t, []byte("hoge"), msg.Data)
		assert.Equal(t, map[string]string{"key": "value"}, msg.Attributes)
	case <-time.After(5 * time.Second):
		t.Error("timeout")
	}
}

func TestPoller_Stop(t *testing.T) { //nolint:paralleltest
	recvCh := make(chan *pubsub.Message, 1)
	handler := func(_ context.Context, id string, data []byte, attributes Attributes) bool {
		// heavy operation to confirm stop
		time.Sleep(5 * time.Second)
		recvCh <- &pubsub.Message{ID: id, Data: data, Attributes: attributes}
		return true
	}
	p, err := NewPoller(context.Background(), testProjectID, testServiceName, testSubscriptionID, WithHandler(handler))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go p.Run(ctx)
	res := p.client.Topic(testTopicID).Publish(context.Background(), &pubsub.Message{
		Data:       []byte("hoge"),
		Attributes: map[string]string{"key": "value"},
	})
	_, err = res.Get(context.Background())
	require.NoError(t, err)

	var msg *pubsub.Message

	time.Sleep(1 * time.Second)
	// Stop immediately to confirm graceful stop.
	p.Stop()
	select {
	case msg = <-recvCh:
	case <-time.After(10 * time.Second):
		t.Error("timeout")
	}

	require.NotNil(t, msg)
	assert.NotEmpty(t, msg.ID)
	assert.Equal(t, []byte("hoge"), msg.Data)
	assert.Equal(t, map[string]string{"key": "value"}, msg.Attributes)
}
