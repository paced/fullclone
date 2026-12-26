package clone

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/paced/fullclone/internal/plan"
	"github.com/paced/fullclone/internal/provider"
)

const (
	repositoryDirectoryPermission = 0o755
	gitCommand                    = "git"
	gitCloneArgument              = "clone"
)

type cloneOutcome int

const (
	outcomeUnknown cloneOutcome = iota
	outcomeCloned
	outcomeSkipped
)

func Run(
	ctx context.Context,
	plannedRepositories []*plan.PlannedRepository,
	output, errorOutput io.Writer,
) error {
	var (
		clonedCount, skippedCount int
		failures                  []error
	)

	for _, plannedRepository := range plannedRepositories {
		outcome, err := clonePlannedRepository(
			ctx,
			plannedRepository,
			output,
			errorOutput,
		)
		if err != nil {
			failures = append(failures, err)
			continue
		}

		switch outcome {
		case outcomeCloned:
			clonedCount++
		case outcomeSkipped:
			skippedCount++
		}
	}

	fmt.Fprintf(
		output,
		"\n%d cloned, %d skipped, %d failed\n",
		clonedCount,
		skippedCount,
		len(failures),
	)

	if len(failures) > 0 {
		return errors.Join(failures...)
	}

	return nil
}

func clonePlannedRepository(
	ctx context.Context,
	plannedRepository *plan.PlannedRepository,
	output, errorOutput io.Writer,
) (cloneOutcome, error) {
	destination := filepath.Join(
		plannedRepository.Directory,
		plannedRepository.DirectoryName,
	)
	repositoryLabel := formatRepositoryLabel(plannedRepository)

	if _, err := os.Stat(destination); err == nil {
		fmt.Fprintf(
			output,
			"skip  %s (exists: %s)\n",
			repositoryLabel,
			destination,
		)

		return outcomeSkipped, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return outcomeUnknown, fmt.Errorf("check %s: %w", destination, err)
	}

	if err := os.MkdirAll(
		plannedRepository.Directory,
		repositoryDirectoryPermission,
	); err != nil {
		return outcomeUnknown, fmt.Errorf(
			"create directory %s: %w",
			plannedRepository.Directory,
			err,
		)
	}

	cloneURL := provider.BuildCloneURL(
		plannedRepository.Account,
		plannedRepository.Repository,
	)
	fmt.Fprintf(output, "clone %s -> %s\n", repositoryLabel, destination)

	cmd := exec.CommandContext(
		ctx,
		gitCommand,
		gitCloneArgument,
		cloneURL,
		destination,
	)
	cmd.Stdout = output
	cmd.Stderr = errorOutput
	if err := cmd.Run(); err != nil {
		return outcomeUnknown, fmt.Errorf("clone %s: %w", repositoryLabel, err)
	}

	return outcomeCloned, nil
}

func formatRepositoryLabel(plannedRepository *plan.PlannedRepository) string {
	return provider.ResolveRepositoryFullName(
		plannedRepository.Account,
		plannedRepository.Repository,
	)
}
