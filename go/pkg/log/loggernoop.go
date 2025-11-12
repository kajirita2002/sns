package log

import (
	"context"
	"os"
)

type noopLogger struct {
}

func NewNoopLogger() Logger {
	return &noopLogger{}
}

func (l *noopLogger) Debug(_ context.Context, _ string, _ ...Field) {
}

func (l *noopLogger) Info(_ context.Context, _ string, _ ...Field) {
}

func (l *noopLogger) Warn(_ context.Context, _ string, _ ...Field) {
}

func (l *noopLogger) Error(_ context.Context, _ string, _ ...Field) {
}

func (l *noopLogger) Fatal(_ context.Context, _ string, _ ...Field) {
	os.Exit(1)
}

func (l *noopLogger) Panic(_ context.Context, msg string, _ ...Field) {
	panic(msg)
}

func (l *noopLogger) NewChildWithName(_ string) Logger {
	return l
}

func (l *noopLogger) NewChildWithFields(_ ...Field) Logger {
	return l
}

func (l *noopLogger) GetLogLevel() Level {
	return LevelDebug
}

func (l *noopLogger) Close() error {
	return nil
}
