package log

import (
	"context"
)

type Logger interface {
	Debug(ctx context.Context, msg string, fs ...Field)
	Info(ctx context.Context, msg string, fs ...Field)
	Warn(ctx context.Context, msg string, fs ...Field)
	Error(ctx context.Context, msg string, fs ...Field)
	Fatal(ctx context.Context, msg string, fs ...Field)
	Panic(ctx context.Context, msg string, fs ...Field)

	NewChildWithName(n string) Logger
	NewChildWithFields(fs ...Field) Logger

	GetLogLevel() Level

	Close() error
}

// LogFielder is an interface that can be implemented by types
// that want to provide custom fields to the logger.
// Any type that implements this interface can be passed to the logger with Any function.
//
//nolint:revive
type LogFielder interface {
	LogFields() []Field
}

type Config struct {
	MinLevel Level
	Encoder  Encoder
	Backend  Backend

	StackTraceEnabled  bool
	StackTraceMinLevel Level

	ServiceNameField string
	VersionField     string
	EnvField         string

	ServiceContextDisabled bool
}

type Option func(c *Config)

func WithMinLevel(l Level) Option {
	return func(c *Config) {
		if isAcceptableLevel(l) {
			c.MinLevel = l
		}
	}
}

func WithEncoder(e Encoder) Option {
	return func(c *Config) {
		if isAcceptableEncoder(e) {
			c.Encoder = e
		}
	}
}

func WithStackTrace(minLevel Level) Option {
	return func(c *Config) {
		if isAcceptableLevel(minLevel) {
			c.StackTraceEnabled = true
			c.StackTraceMinLevel = minLevel
		}
	}
}

func WithBackend(b Backend) Option {
	return func(c *Config) {
		if isAcceptableBackend(b) {
			c.Backend = b
		}
	}
}

func WithServiceName(n string) Option {
	return func(c *Config) {
		c.ServiceNameField = n
	}
}

func WithVersion(v string) Option {
	return func(c *Config) {
		c.VersionField = v
	}
}

func WithEnv(e string) Option {
	return func(c *Config) {
		c.EnvField = e
	}
}

func WithoutServiceContext() Option {
	return func(c *Config) {
		c.ServiceContextDisabled = true
	}
}
