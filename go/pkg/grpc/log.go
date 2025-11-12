package grpc

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zapgrpc"
	"google.golang.org/grpc/grpclog"

	"github.com/kajirita2002/sns/go/pkg/log"
)

func init() {
	// GRPC_GO_LOG_SEVERITY_LEVEL
	// see https://github.com/grpc/grpc-go/blob/v1.50.1/grpclog/loggerv2.go#L140-L155
	var zapLogLevel zapcore.Level
	logLevel := os.Getenv("GRPC_GO_LOG_SEVERITY_LEVEL")
	switch logLevel {
	case "", "ERROR", "error": // If env is unset, set level to ERROR.
		zapLogLevel = zap.ErrorLevel
	case "WARNING", "warning":
		zapLogLevel = zap.WarnLevel
	case "INFO", "info":
		zapLogLevel = zap.InfoLevel
	}

	// GRPC_GO_LOG_VERBOSITY_LEVEL is not supported

	l := log.With(zap.String("role", "grpc"))
	l = l.WithOptions(zap.WrapCore(func(core zapcore.Core) zapcore.Core {
		newCore, err := zapcore.NewIncreaseLevelCore(core, zapLogLevel)
		if err != nil {
			l.Warn("grpc: failed to increase log level",
				zap.Error(err),
				zap.String("level", zapLogLevel.String()),
			)
			return core
		}
		return newCore
	}))
	grpclog.SetLoggerV2(zapgrpc.NewLogger(l))
}
