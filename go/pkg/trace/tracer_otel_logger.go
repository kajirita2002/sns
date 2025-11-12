package trace

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"

	"github.com/kajirita2002/sns/go/pkg/log"
)

type otelLogger struct {
	logger    log.Logger
	verbosity int
}

func newOtelLogger(verbosity int, logger log.Logger) *otelLogger {
	return &otelLogger{
		logger:    logger.NewChildWithFields(log.String("role", "otel")),
		verbosity: verbosity,
	}
}

func (l *otelLogger) Init(logr.RuntimeInfo) {}

func (l *otelLogger) Enabled(level int) bool {
	return level <= l.verbosity
}

func (l *otelLogger) Info(level int, msg string, keysAndValues ...interface{}) {
	l.withValues(keysAndValues...).
		logger.
		NewChildWithFields(log.Int("logrLevel", level)).
		Info(context.Background(), msg)
}

func (l *otelLogger) Error(err error, msg string, keysAndValues ...interface{}) {
	l.withValues(keysAndValues...).
		logger.
		Error(context.Background(), msg, log.Error(err))
}

func (l *otelLogger) withValues(keysAndValues ...interface{}) *otelLogger {
	const fieldLen = 2
	fields := make([]log.Field, 0, len(keysAndValues)/fieldLen)
	for i := 0; i < len(keysAndValues); i += 2 {
		fields = append(fields,
			log.Any(fmt.Sprintf("%s", keysAndValues[i]), keysAndValues[i+1]))
	}
	return &otelLogger{
		logger: l.logger.NewChildWithFields(fields...),
	}
}

func (l *otelLogger) WithValues(keysAndValues ...interface{}) logr.LogSink {
	return l.withValues(keysAndValues...)
}

func (l *otelLogger) WithName(name string) logr.LogSink {
	return &otelLogger{
		logger: l.logger.NewChildWithFields(log.String("logrName", name)),
	}
}
