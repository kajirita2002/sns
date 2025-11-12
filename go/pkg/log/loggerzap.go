package log

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"syscall"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type zapLogger struct {
	z *zap.Logger
}

func newZapLogger(cfg *Config) Logger {
	var (
		encoder = zapEncoder(cfg.Encoder)
		sink    = zapcore.Lock(zapcore.AddSync(os.Stderr))
		level   = zapLevel(cfg.MinLevel)
		core    = zapcore.NewCore(encoder, sink, level)
	)

	opts := make([]zap.Option, 0, 1)
	if cfg.StackTraceEnabled {
		minLevel := zapLevel(cfg.StackTraceMinLevel)
		opts = append(opts, zap.AddStacktrace(minLevel))
	}
	zl := zap.New(core, opts...)

	return &zapLogger{
		z: zl,
	}
}

func (l *zapLogger) Debug(ctx context.Context, msg string, fs ...Field) {
	cfs := commonFieldsFromContext(ctx)
	fs = append(fs, cfs...)
	zfs := zapFields(fs)

	l.z.Debug(msg, zfs...)
}

func (l *zapLogger) Info(ctx context.Context, msg string, fs ...Field) {
	cfs := commonFieldsFromContext(ctx)
	fs = append(fs, cfs...)
	zfs := zapFields(fs)

	l.z.Info(msg, zfs...)
}

func (l *zapLogger) Warn(ctx context.Context, msg string, fs ...Field) {
	cfs := commonFieldsFromContext(ctx)
	fs = append(fs, cfs...)
	zfs := zapFields(fs)

	l.z.Warn(msg, zfs...)
}

func (l *zapLogger) Error(ctx context.Context, msg string, fs ...Field) {
	cfs := commonFieldsFromContext(ctx)
	fs = append(fs, cfs...)
	zfs := zapFields(fs)

	l.z.Error(msg, zfs...)

	addSpanEvent(ctx, msg, fs...)
}

func (l *zapLogger) Fatal(ctx context.Context, msg string, fs ...Field) {
	cfs := commonFieldsFromContext(ctx)
	fs = append(fs, cfs...)
	zfs := zapFields(fs)

	l.z.Fatal(msg, zfs...)
}

func (l *zapLogger) Panic(ctx context.Context, msg string, fs ...Field) {
	cfs := commonFieldsFromContext(ctx)
	fs = append(fs, cfs...)
	zfs := zapFields(fs)

	l.z.Panic(msg, zfs...)
}

func (l *zapLogger) NewChildWithName(name string) Logger {
	n := l.z.Named(name)
	return &zapLogger{z: n}
}

func (l *zapLogger) NewChildWithFields(fs ...Field) Logger {
	var (
		zfs = zapFields(fs)
		n   = l.z.With(zfs...)
	)
	return &zapLogger{z: n}
}

func (l *zapLogger) GetLogLevel() Level {
	return Level(l.z.Level().String())
}

func (l *zapLogger) Close() error {
	err := l.z.Sync()

	// Workaround for current bug in zap:
	// https://github.com/uber-go/zap/issues/991#issuecomment-962098428
	var pathErr *fs.PathError
	if errors.Is(err, syscall.ENOTTY) || errors.As(err, &pathErr) {
		return nil
	}

	return err
}

func zapLevel(l Level) zapcore.Level {
	switch l {
	case LevelDebug:
		return zap.DebugLevel
	case LevelInfo:
		return zap.InfoLevel
	case LevelWarn:
		return zap.WarnLevel
	case LevelError:
		return zap.ErrorLevel
	case LevelFatal:
		return zap.FatalLevel
	default:
		return zap.InfoLevel
	}
}

//nolint:exhaustive
func zapEncoder(e Encoder) zapcore.Encoder {
	switch e {
	case EncoderGCP:
		cfg := zap.NewProductionEncoderConfig()
		cfg.TimeKey = "time"
		cfg.MessageKey = "message"
		cfg.LevelKey = "severity"
		cfg.CallerKey = ""
		cfg.EncodeLevel = zapLevelEncoderForGCP
		cfg.EncodeTime = zapcore.RFC3339NanoTimeEncoder

		return zapcore.NewJSONEncoder(cfg)

	case EncoderJSON:
		cfg := zap.NewProductionEncoderConfig()
		return zapcore.NewJSONEncoder(cfg)

	default:
		cfg := zap.NewDevelopmentEncoderConfig()
		cfg.TimeKey = ""
		cfg.EncodeLevel = zapLevelEncoderForConsole
		cfg.EncodeTime = zapcore.RFC3339TimeEncoder
		cfg.EncodeDuration = zapcore.StringDurationEncoder

		return zapcore.NewConsoleEncoder(cfg)
	}
}

// https://cloud.google.com/logging/docs/reference/v2/rest/v2/LogEntry#LogSeverity
func zapLevelEncoderForGCP(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	var severity string

	//nolint:exhaustive
	switch l {
	case zapcore.DebugLevel:
		severity = "DEBUG"
	case zapcore.InfoLevel:
		severity = "INFO"
	case zapcore.WarnLevel:
		severity = "WARNING"
	case zapcore.ErrorLevel:
		severity = "ERROR"
	case zapcore.DPanicLevel:
		severity = "CRITICAL"
	case zapcore.PanicLevel:
		severity = "ALERT"
	case zapcore.FatalLevel:
		severity = "EMERGENCY"
	default:
		severity = "DEFAULT"
	}

	enc.AppendString(severity)
}

func zapLevelEncoderForConsole(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	var prefix string

	//nolint:exhaustive
	switch level {
	case zap.DebugLevel:
		prefix = "[D]"
	case zap.InfoLevel:
		prefix = "[I]"
	case zap.WarnLevel:
		prefix = "[W]"
	case zap.ErrorLevel:
		prefix = "[E]"
	case zap.PanicLevel, zap.DPanicLevel:
		prefix = "[P]"
	case zap.FatalLevel:
		prefix = "[F]"
	default:
		return
	}

	enc.AppendString(prefix)
}

func zapFields(fs []Field) []zap.Field {
	zfs := make([]zap.Field, 0, len(fs))
	for _, f := range fs {
		zfs = append(zfs, zapField(f))
	}
	return zfs
}

//nolint:gocyclo
func zapField(f Field) zap.Field {
	//nolint:exhaustive
	switch f.typ {
	case FieldTypeString:
		return convertToZapType(f.key, f.val, zap.String)
	case FieldTypeStrings:
		return convertToZapType(f.key, f.val, zap.Strings)
	case FieldTypeInt:
		return convertToZapType(f.key, f.val, zap.Int)
	case FieldTypeInt32:
		return convertToZapType(f.key, f.val, zap.Int32)
	case FieldTypeInt32s:
		return convertToZapType(f.key, f.val, zap.Int32s)
	case FieldTypeInt64:
		return convertToZapType(f.key, f.val, zap.Int64)
	case FieldTypeInt64s:
		return convertToZapType(f.key, f.val, zap.Int64s)
	case FieldTypeFloat32:
		return convertToZapType(f.key, f.val, zap.Float32)
	case FieldTypeFloat32s:
		return convertToZapType(f.key, f.val, zap.Float32s)
	case FieldTypeFloat64:
		return convertToZapType(f.key, f.val, zap.Float64)
	case FieldTypeFloat64s:
		return convertToZapType(f.key, f.val, zap.Float64s)
	case FieldTypeUint:
		return convertToZapType(f.key, f.val, zap.Uint)
	case FieldTypeUint8:
		return convertToZapType(f.key, f.val, zap.Uint8)
	case FieldTypeUint16:
		return convertToZapType(f.key, f.val, zap.Uint16)
	case FieldTypeUint32:
		return convertToZapType(f.key, f.val, zap.Uint32)
	case FieldTypeUint64:
		return convertToZapType(f.key, f.val, zap.Uint64)
	case FieldTypeBool:
		return convertToZapType(f.key, f.val, zap.Bool)
	case FieldTypeTime:
		return convertToZapType(f.key, f.val, zap.Time)
	case FieldTypeDuration:
		return convertToZapType(f.key, f.val, zap.Duration)
	case FieldTypeError:
		return convertToZapType(f.key, f.val, zap.NamedError)
	case FieldTypeErrors:
		if errs, ok := f.val.([]error); ok {
			return zap.Errors(f.key, errs)
		}
		return zap.Any(f.key, f.val)
	case FieldTypeFielder:
		if logFielderVal, ok := f.val.(LogFielder); ok {
			return zap.Object(f.key, zapFielder{fielder: logFielderVal})
		}
		return zap.Any(f.key, f.val)
	case FieldTypeFielders:
		return zap.Array(f.key, zapFielders{fielders: f.valFielders})
	}

	// Check if the value passed via Any is a LogFielder.
	if lf, ok := f.val.(LogFielder); ok {
		return zap.Object(f.key, zapFielder{fielder: lf})
	}

	// Otherwise, return the value as is.
	return zap.Any(f.key, f.val)
}

func convertToZapType[T any](key string, val any, f func(string, T) zap.Field) zap.Field {
	if convertedVal, ok := val.(T); ok {
		return f(key, convertedVal)
	}
	return zap.Any(key, val)
}

type zapFielder struct {
	fielder LogFielder
}

func (z zapFielder) MarshalLogObject(e zapcore.ObjectEncoder) error {
	for _, f := range z.fielder.LogFields() {
		zf := zapField(f)
		zf.AddTo(e)
	}
	return nil
}

type zapFielders struct {
	fielders []LogFielder
}

func (z zapFielders) MarshalLogArray(e zapcore.ArrayEncoder) error {
	for _, f := range z.fielders {
		zo := zapFielder{fielder: f}
		if err := e.AppendObject(zo); err != nil {
			return err
		}
	}
	return nil
}
