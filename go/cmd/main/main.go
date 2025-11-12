package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"go.uber.org/automaxprocs/maxprocs"

	"github.com/kajirita2002/sns/go/pkg/log"
)

func main() {
	logger := newMaxprocsLogger()

	// set GOMAXPROCS
	if _, err := maxprocs.Set(maxprocs.Logger(logger.Printf)); err != nil {
		logger.Warn(context.Background(), "Failed to set GOMAXPROCS", log.Error(err))
	}
	c := &cobra.Command{Use: "755-post [command]"}
	registerCommand(c)
	if err := c.Execute(); err != nil {
		os.Exit(1)
	}
}

func newMaxprocsLogger() *maxprocsLogger {
	return &maxprocsLogger{Logger: log.New()}
}

type maxprocsLogger struct {
	log.Logger
}

func (m *maxprocsLogger) Printf(format string, v ...interface{}) {
	m.Info(context.Background(), "maxprocs error", log.String("detail", fmt.Sprintf(format, v...)))
}
