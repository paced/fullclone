package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/paced/fullclone/internal/config"
	"github.com/paced/fullclone/internal/setup"
)

func buildConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Interactively add or update accounts in the config file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, arguments []string) error {
			return setup.Run(cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}

	configPath, err := config.ResolvePath()
	if err == nil {
		cmd.Long = fmt.Sprintf(
			"Interactively add or update accounts in the config file at %s.",
			configPath,
		)
	}

	return cmd
}
