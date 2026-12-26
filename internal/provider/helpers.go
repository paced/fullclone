package provider

import (
	"fmt"
	"strings"

	"github.com/paced/fullclone/internal/account"
)

func ResolveRepositoryFullName(
	accountConfig account.Account,
	repository Repository,
) string {
	repositoryFullName := strings.Trim(repository.FullName, "/")
	if repositoryFullName == "" {
		return accountConfig.User + "/" + repository.Name
	}

	return repositoryFullName
}

func BuildCloneURL(accountConfig account.Account, repository Repository) string {
	return fmt.Sprintf(
		"git@%s:%s.git",
		accountConfig.SSHHost,
		ResolveRepositoryFullName(accountConfig, repository),
	)
}
