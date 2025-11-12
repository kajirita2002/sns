package log

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/buildstamp"
)

// NOTE: If you are using gopkg/appcmd, you don't need to use these functions.
// The tracer is automatically created by appcmd.
// https://github.com/kajirita2002/sns/protogotree/main/gopkg/appcmd

// NewLoggerFromEnvs creates a new Logger from the specified environment variables.
//
// Configurable environment variables:
// ABM_LOG_ENABLED (e.g. "true")
// ABM_LOG_LEVEL (e.g. "info")
// ABM_LOG_ENCODER (e.g. "gcp")
//
// service: The name of the service. (e.g. "775-user")
// env: The environment of the service. (e.g. "development", "staging", "production")
// version: The version of the service. (e.g. "1.0.0")
func NewLoggerFromEnvs(service, env, version string) Logger {
	var (
		enabled = os.Getenv("ABM_LOG_ENABLED")
		level   = os.Getenv("ABM_LOG_LEVEL")
		encoder = os.Getenv("ABM_LOG_ENCODER")
	)

	if strings.ToLower(enabled) == "false" {
		return NewNoopLogger()
	}

	return New(
		WithServiceName(service),
		WithEnv(env),
		WithVersion(version),
		WithEncoder(Encoder(encoder)),
		WithMinLevel(Level(level)),
	)
}

// New creates a new logger with the given options.
func New(opts ...Option) Logger {
	var (
		serviceName            = os.Getenv("ABM_NAME")
		env                    = os.Getenv("ABM_ENV")
		enabled                = os.Getenv("ABM_LOG_ENABLED")
		level                  = os.Getenv("ABM_LOG_LEVEL")
		encoder                = os.Getenv("ABM_LOG_ENCODER")
		serviceContextDisabled = os.Getenv("ABM_LOG_SERVICE_CONTEXT_DISABLED")
	)

	if strings.ToLower(enabled) == "false" {
		return NewNoopLogger()
	}

	cfg := &Config{
		MinLevel:               LevelInfo,
		Encoder:                EncoderJSON,
		Backend:                BackendZap,
		ServiceNameField:       serviceName,
		EnvField:               env,
		VersionField:           buildstamp.Version(),
		ServiceContextDisabled: strings.ToLower(serviceContextDisabled) == "true",
	}
	if level != "" {
		cfg.MinLevel = Level(level)
	}
	if encoder != "" {
		cfg.Encoder = Encoder(encoder)
	}
	for _, opt := range opts {
		opt(cfg)
	}

	var logger Logger
	switch cfg.Backend {
	case BackendZap:
		logger = newZapLogger(cfg)
	case BackendNoop:
		logger = NewNoopLogger()
	case BackendSlog:
		panic("not implemented")
	default:
		panic("unknown backend")
	}

	if cfg.ServiceContextDisabled {
		return logger
	}

	return logger.NewChildWithFields(
		Group("serviceContext",
			String("service", cfg.ServiceNameField),
			String("version", cfg.VersionField),
			String("env", cfg.EnvField),
		),
	)
}

// This is a helper function for old services in abema-backend.
// Should not be used in new services.
// NewFromZap creates a new logger from a zap logger.
func NewFromZap(l *zap.Logger) Logger {
	return &zapLogger{
		z: l,
	}
}

// Allow to convert from Logger to std logger. Support in cases where config take a std logger instead of Logger.
// NewStdLogger create a new std logger from Logger and context
func NewStdLogger(ctx context.Context, l Logger, lvl Level) *log.Logger {
	method := l.Info
	switch lvl {
	case LevelDebug:
		method = l.Debug
	case LevelInfo:
		method = l.Info
	case LevelWarn:
		method = l.Warn
	case LevelError:
		method = l.Error
	case LevelFatal:
		method = l.Fatal
	}
	logFunc := func(s string) {
		method(ctx, s)
	}
	return log.New(&stdLogger{logFunc: logFunc}, "" /* prefix */, 0 /* flags */)
}

type stdLogger struct {
	logFunc func(string)
}

func (l *stdLogger) Write(p []byte) (int, error) {
	p = bytes.TrimSpace(p)
	l.logFunc(string(p))
	return len(p), nil
}
