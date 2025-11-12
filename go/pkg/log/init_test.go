package log

import (
	"context"
	"testing"
)

func TestNewStdLoggerFromLogger(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	logger := New(WithMinLevel(LevelDebug))

	tcs := []struct {
		name  string
		level Level
	}{
		{
			name:  "LevelDebug",
			level: LevelDebug,
		},
		{
			name:  "LevelInfo",
			level: LevelInfo,
		},
		{
			name:  "LevelWarn",
			level: LevelWarn,
		},
		{
			name:  "LevelError",
			level: LevelError,
		},
		// no fatal level test case
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cl := logger.NewChildWithFields(String("level", tc.level.String()))
			slogger := NewStdLogger(ctx, cl, tc.level)

			if slogger == nil {
				t.Fatal("slogger should not be nil")
			}

			slogger.Println("Hello World")
			slogger.Print("Hello World")
			slogger.Printf("Hello World %s", "775")
		})
	}
}
