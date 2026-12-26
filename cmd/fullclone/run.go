package main

import (
	"github.com/spf13/cobra"

	"github.com/paced/fullclone/internal/pipeline"
)

func buildRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "run",
		Short: "Clone missing non-archived repositories",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, arguments []string) error {
			return pipeline.Run(
				cmd.Context(),
				cmd.OutOrStdout(),
				cmd.ErrOrStderr(),
			)
		},
	}
}
