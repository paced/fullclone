package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
)

const (
	appName     = "fullclone"
	exitFailure = 1
)

func main() {
	ctx, stopSignals := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stopSignals()

	if err := buildRootCommand().ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", appName, err)
		os.Exit(exitFailure)
	}
}

func buildRootCommand() *cobra.Command {
	rootCommand := &cobra.Command{
		Use:           appName,
		Short:         "Clone repositories for GitHub and Forgejo accounts",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCommand.SetIn(os.Stdin)
	rootCommand.SetOut(os.Stdout)
	rootCommand.SetErr(os.Stderr)
	rootCommand.CompletionOptions.DisableDefaultCmd = true
	rootCommand.AddCommand(buildConfigCommand(), buildRunCommand())

	return rootCommand
}
