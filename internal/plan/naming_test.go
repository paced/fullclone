package plan

import (
	"testing"

	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/provider"
)

func TestResolvePrefix(test *testing.T) {
	testCases := []struct {
		name         string
		providerName string
		expected     string
	}{
		{
			name:         "github",
			providerName: account.ProviderGitHub,
			expected:     "gh",
		},
		{
			name:         "forgejo",
			providerName: account.ProviderForgejo,
			expected:     "fj",
		},
		{
			name:         "unknown",
			providerName: "other",
			expected:     "other",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			actual := resolvePrefix(testCase.providerName)
			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}

func TestBuildDefaultSSHHost(test *testing.T) {
	testCases := []struct {
		name         string
		providerName string
		expected     string
	}{
		{
			name:         "github",
			providerName: account.ProviderGitHub,
			expected:     "gh-paced",
		},
		{
			name:         "forgejo",
			providerName: account.ProviderForgejo,
			expected:     "fj-paced",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			actual := BuildDefaultSSHHost(testCase.providerName, "paced")
			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}

func TestAssignNames(test *testing.T) {
	testCases := []struct {
		name                string
		plannedRepositories []*PlannedRepository
		expected            []string
	}{
		{
			name: "same name across providers in same directory",
			plannedRepositories: []*PlannedRepository{
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/paced",
					"dotfiles",
				),
				createNamingPlan(
					account.ProviderForgejo,
					"paced",
					"/repos/paced",
					"dotfiles",
				),
			},
			expected: []string{"gh-dotfiles", "fj-dotfiles"},
		},
		{
			name: "same name across users in same directory",
			plannedRepositories: []*PlannedRepository{
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/shared",
					"dotfiles",
				),
				createNamingPlan(
					account.ProviderGitHub,
					"other",
					"/repos/shared",
					"dotfiles",
				),
			},
			expected: []string{"gh-paced-dotfiles", "gh-other-dotfiles"},
		},
		{
			name: "same name in different directories is kept",
			plannedRepositories: []*PlannedRepository{
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/paced",
					"dotfiles",
				),
				createNamingPlan(
					account.ProviderForgejo,
					"paced",
					"/repos/other",
					"dotfiles",
				),
			},
			expected: []string{"dotfiles", "dotfiles"},
		},
		{
			name: "unrelated repositories are kept",
			plannedRepositories: []*PlannedRepository{
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/paced",
					"dotfiles",
				),
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/paced",
					"notes",
				),
			},
			expected: []string{"dotfiles", "notes"},
		},
		{
			name: "still duplicated after user is appended",
			plannedRepositories: []*PlannedRepository{
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/paced",
					"dotfiles",
				),
				createNamingPlan(
					account.ProviderGitHub,
					"paced",
					"/repos/paced",
					"dotfiles",
				),
			},
			expected: []string{"gh-paced-dotfiles", "gh-paced-dotfiles-2"},
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			AssignNames(testCase.plannedRepositories)

			for index, plannedRepository := range testCase.plannedRepositories {
				if plannedRepository.DirectoryName != testCase.expected[index] {
					subtest.Errorf(
						"plan %d name = %q, want %q",
						index,
						plannedRepository.DirectoryName,
						testCase.expected[index],
					)
				}
			}
		})
	}
}

func createNamingPlan(
	providerName, user, directory, repositoryName string,
) *PlannedRepository {
	return &PlannedRepository{
		Account:   account.Account{Provider: providerName, User: user},
		Directory: directory,
		Repository: provider.Repository{
			Name:     repositoryName,
			FullName: user + "/" + repositoryName,
		},
	}
}
