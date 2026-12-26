package provider

import (
	"testing"

	"github.com/paced/fullclone/internal/account"
)

const testUser = "paced"

func TestResolveRepositoryFullName(test *testing.T) {
	testAccount := account.Account{User: testUser}
	testCases := []struct {
		name       string
		repository Repository
		expected   string
	}{
		{
			name:       "uses repository full name",
			repository: Repository{Name: "repo", FullName: "owner/repo"},
			expected:   "owner/repo",
		},
		{
			name:       "trims surrounding slashes",
			repository: Repository{Name: "repo", FullName: "/owner/repo/"},
			expected:   "owner/repo",
		},
		{
			name:       "falls back to account user",
			repository: Repository{Name: "repo"},
			expected:   "paced/repo",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			actual := ResolveRepositoryFullName(testAccount, testCase.repository)
			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}

func TestBuildCloneURL(test *testing.T) {
	testAccount := account.Account{User: testUser, SSHHost: "gh-paced"}
	testCases := []struct {
		name       string
		repository Repository
		expected   string
	}{
		{
			name: "uses repository full name",
			repository: Repository{
				Name:     "repo",
				FullName: "owner/repo",
			},
			expected: "git@gh-paced:owner/repo.git",
		},
		{
			name:       "falls back to account user",
			repository: Repository{Name: "repo"},
			expected:   "git@gh-paced:paced/repo.git",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			actual := BuildCloneURL(testAccount, testCase.repository)
			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}
