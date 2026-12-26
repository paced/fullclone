package plan

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/forgejo"
	"github.com/paced/fullclone/internal/github"
	"github.com/paced/fullclone/internal/path"
	"github.com/paced/fullclone/internal/provider"
)

func Build(
	ctx context.Context,
	accounts []account.Account,
	output io.Writer,
) ([]*PlannedRepository, error) {
	var plannedRepositories []*PlannedRepository

	for _, accountConfig := range accounts {
		directory, err := path.ExpandHome(accountConfig.Directory)
		if err != nil {
			return nil, fmt.Errorf(
				"%s: %w",
				formatAccountLabel(accountConfig),
				err,
			)
		}

		fmt.Fprintf(
			output,
			"Fetching %s repositories for %s...\n",
			accountConfig.Provider,
			accountConfig.User,
		)

		repositories, err := listRepositories(ctx, accountConfig)
		if err != nil {
			return nil, fmt.Errorf(
				"%s: %w",
				formatAccountLabel(accountConfig),
				err,
			)
		}

		fmt.Fprintf(output, "  %d non-archived repositories\n", len(repositories))

		for _, repository := range repositories {
			plannedRepositories = append(
				plannedRepositories,
				&PlannedRepository{
					Account:    accountConfig,
					Directory:  filepath.Clean(directory),
					Repository: repository,
				},
			)
		}
	}

	AssignNames(plannedRepositories)

	return plannedRepositories, nil
}

func listRepositories(
	ctx context.Context,
	accountConfig account.Account,
) ([]provider.Repository, error) {
	var client provider.Client

	switch accountConfig.Provider {
	case account.ProviderGitHub:
		client = github.New("", accountConfig.APIKey)
	case account.ProviderForgejo:
		client = forgejo.New(
			accountConfig.URL,
			accountConfig.APIKey,
		)
	default:
		return nil, fmt.Errorf(
			"unsupported provider %q",
			accountConfig.Provider,
		)
	}

	return client.ListRepositories(ctx)
}

func formatAccountLabel(accountConfig account.Account) string {
	return accountConfig.Provider + " " + accountConfig.User
}
