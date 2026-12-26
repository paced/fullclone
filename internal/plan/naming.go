package plan

import (
	"fmt"

	"github.com/paced/fullclone/internal/account"
)

const (
	githubPrefix  = "gh"
	forgejoPrefix = "fj"

	nameSeparator        = "-"
	duplicateNameFormat  = "%s" + nameSeparator + "%d"
	firstDuplicateSuffix = 2
)

func AssignNames(plannedRepositories []*PlannedRepository) {
	plannedRepositoriesByDirectory := make(map[string][]*PlannedRepository)
	for _, plannedRepository := range plannedRepositories {
		directory := plannedRepository.Directory
		plannedRepositoriesByDirectory[directory] = append(
			plannedRepositoriesByDirectory[directory],
			plannedRepository,
		)
	}

	for _, plannedRepositoriesInDirectory := range plannedRepositoriesByDirectory {
		assignDirectoryNames(plannedRepositoriesInDirectory)
	}
}

func BuildDefaultSSHHost(providerName, user string) string {
	return resolvePrefix(providerName) + nameSeparator + user
}

func assignDirectoryNames(
	plannedRepositoriesInDirectory []*PlannedRepository,
) {
	for _, plannedRepository := range plannedRepositoriesInDirectory {
		plannedRepository.DirectoryName = plannedRepository.Repository.Name
	}

	prefixDuplicates(
		plannedRepositoriesInDirectory,
		formatPrefixedRepositoryName,
	)
	prefixDuplicates(
		plannedRepositoriesInDirectory,
		formatUserPrefixedRepositoryName,
	)
	dedupeNames(plannedRepositoriesInDirectory)
}

func prefixDuplicates(
	plannedRepositoriesInDirectory []*PlannedRepository,
	buildName func(*PlannedRepository) string,
) {
	nameCounts := countNames(plannedRepositoriesInDirectory)
	for _, plannedRepository := range plannedRepositoriesInDirectory {
		if nameCounts[plannedRepository.DirectoryName] > 1 {
			plannedRepository.DirectoryName = buildName(plannedRepository)
		}
	}
}

func countNames(
	plannedRepositoriesInDirectory []*PlannedRepository,
) map[string]int {
	nameCounts := make(map[string]int, len(plannedRepositoriesInDirectory))
	for _, plannedRepository := range plannedRepositoriesInDirectory {
		nameCounts[plannedRepository.DirectoryName]++
	}

	return nameCounts
}

func resolvePrefix(providerName string) string {
	switch providerName {
	case account.ProviderGitHub:
		return githubPrefix
	case account.ProviderForgejo:
		return forgejoPrefix
	default:
		return providerName
	}
}

func formatPrefixedRepositoryName(plannedRepository *PlannedRepository) string {
	return resolvePrefix(plannedRepository.Account.Provider) +
		nameSeparator + plannedRepository.Repository.Name
}

func formatUserPrefixedRepositoryName(
	plannedRepository *PlannedRepository,
) string {
	return resolvePrefix(plannedRepository.Account.Provider) +
		nameSeparator + plannedRepository.Account.User +
		nameSeparator + plannedRepository.Repository.Name
}

func dedupeNames(plannedRepositoriesInDirectory []*PlannedRepository) {
	usedNames := make(map[string]struct{}, len(plannedRepositoriesInDirectory))
	for _, plannedRepository := range plannedRepositoriesInDirectory {
		repositoryName := plannedRepository.DirectoryName
		for suffix := firstDuplicateSuffix; ; suffix++ {
			if _, isUsed := usedNames[repositoryName]; !isUsed {
				break
			}

			repositoryName = fmt.Sprintf(
				duplicateNameFormat,
				plannedRepository.DirectoryName,
				suffix,
			)
		}

		usedNames[repositoryName] = struct{}{}
		plannedRepository.DirectoryName = repositoryName
	}
}
