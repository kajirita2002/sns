package main

import (
	"github.com/spf13/cobra"

	"github.com/kajirita2002/sns/go/cmd/server"
	"github.com/kajirita2002/sns/go/config"
)

func registerCommand(registry *cobra.Command) {
	registry.AddCommand(
		serverNewApp(),
	)
}

func serverNewApp() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "server",
		Short:   "755 server",
		Version: config.Version(),
	}

	app, newAppErr := server.NewApp()
	cmd.RunE = func(_ *cobra.Command, _ []string) error {
		if newAppErr != nil {
			return newAppErr
		}
		return app.Run()
	}
	cmd.SetHelpFunc(func(_ *cobra.Command, _ []string) {
		_ = config.Usage(app)
	})
	return cmd
}
