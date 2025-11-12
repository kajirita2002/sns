package accesslog

import (
	"bytes"
	"context"

	"github.com/kajirita2002/sns/go/pkg/pubsub"
)

type LogPublisher struct {
	publisher pubsub.Publisher
}

func NewPubSubLogWriter(cli pubsub.Publisher) *LogPublisher {
	return &LogPublisher{
		publisher: cli,
	}
}

func (l *LogPublisher) Write(ctx context.Context, entry AvroAccessLogSchema) error {
	var buf bytes.Buffer
	if err := entry.Serialize(&buf); err != nil {
		return err
	}
	msg := pubsub.PublishMessage{
		Data:       buf.Bytes(),
		Attributes: pubsub.Attributes{"id": entry.ID(), "version": entry.SchemaVersion()},
	}
	_, err := l.publisher.PublishAsync(ctx, msg)
	if err != nil {
		return err
	}
	return nil
}
