package log

type Backend string

const (
	BackendZap  Backend = "zap"
	BackendSlog Backend = "slog"
	BackendNoop Backend = "noop"
)

func isAcceptableBackend(b Backend) bool {
	return b == BackendZap || b == BackendSlog || b == BackendNoop
}
