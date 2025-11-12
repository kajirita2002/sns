package log

// Level represents the importance of a log event.
// The higher the level, the more important the event.
type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelFatal Level = "fatal"
)

func (l Level) String() string {
	return string(l)
}

func isAcceptableLevel(l Level) bool {
	return l == LevelDebug || l == LevelInfo || l == LevelWarn || l == LevelError || l == LevelFatal
}
