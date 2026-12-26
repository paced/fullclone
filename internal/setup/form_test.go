package setup

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/paced/fullclone/internal/account"
)

func TestCollectProvider(test *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "defaults to github", input: "\n", expected: account.ProviderGitHub},
		{
			name:     "accepts forgejo",
			input:    "forgejo\n",
			expected: account.ProviderForgejo,
		},
		{
			name:     "retries after invalid provider",
			input:    "gitlab\ngithub\n",
			expected: account.ProviderGitHub,
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			reader := buildInputReader(
				strings.NewReader(testCase.input),
				io.Discard,
			)
			actual, err := collectProvider(reader)
			if err != nil {
				subtest.Fatal(err)
			}

			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}

func TestCollectAccount(test *testing.T) {
	testCases := []struct {
		name            string
		input           string
		accounts        []account.Account
		expectedAccount account.Account
	}{
		{
			name:  "uses github defaults",
			input: "\npaced\n\nsecret\n\n",
			expectedAccount: account.Account{
				Provider:  account.ProviderGitHub,
				User:      "paced",
				SSHHost:   "gh-paced",
				APIKey:    "secret",
				Directory: "~/projects/paced",
			},
		},
		{
			name:  "trims forgejo url",
			input: "forgejo\npaced\nhttps://git.example.com/\n\nsecret\n\n",
			expectedAccount: account.Account{
				Provider:  account.ProviderForgejo,
				URL:       "https://git.example.com",
				User:      "paced",
				SSHHost:   "fj-paced",
				APIKey:    "secret",
				Directory: "~/projects/paced",
			},
		},
		{
			name:  "reuses last forgejo url",
			input: "forgejo\npaced\n\n\nsecret\n\n",
			accounts: []account.Account{
				{
					Provider: account.ProviderForgejo,
					URL:      "https://git.example.com",
					User:     "other",
				},
			},
			expectedAccount: account.Account{
				Provider:  account.ProviderForgejo,
				URL:       "https://git.example.com",
				User:      "paced",
				SSHHost:   "fj-paced",
				APIKey:    "secret",
				Directory: "~/projects/paced",
			},
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			reader := buildInputReader(
				strings.NewReader(testCase.input),
				io.Discard,
			)
			actual, err := collectAccount(reader, testCase.accounts)
			if err != nil {
				subtest.Fatal(err)
			}

			if !reflect.DeepEqual(actual, testCase.expectedAccount) {
				subtest.Errorf(
					"account = %+v, want %+v",
					actual,
					testCase.expectedAccount,
				)
			}
		})
	}
}

func TestFindLastForgejoURL(test *testing.T) {
	testCases := []struct {
		name     string
		accounts []account.Account
		expected string
	}{
		{name: "returns empty without forgejo account"},
		{
			name: "returns last forgejo url",
			accounts: []account.Account{
				{
					Provider: account.ProviderGitHub,
					URL:      "https://github.example.com",
				},
				{
					Provider: account.ProviderForgejo,
					URL:      "https://first.example.com",
				},
				{
					Provider: account.ProviderForgejo,
					URL:      "https://last.example.com",
				},
			},
			expected: "https://last.example.com",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			actual := findLastForgejoURL(testCase.accounts)
			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}
