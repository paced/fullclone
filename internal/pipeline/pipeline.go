package pipeline

import (
	"context"
	"errors"
	"io"

	"github.com/paced/fullclone/internal/clone"
	"github.com/paced/fullclone/internal/config"
	"github.com/paced/fullclone/internal/plan"
)

func Run(
	ctx context.Context,
	output io.Writer,
	errorOutput io.Writer,
) error {
	accounts, err := config.Load()
	if err != nil {
		return err
	}

	if len(accounts) == 0 {
		return errors.New("no accounts configured; run `fullclone config` first")
	}

	plannedRepositories, err := plan.Build(ctx, accounts, output)
	if err != nil {
		return err
	}

	return clone.Run(
		ctx,
		plannedRepositories,
		output,
		errorOutput,
	)
}
