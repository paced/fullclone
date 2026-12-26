package account

import "testing"

func TestValidate(test *testing.T) {
	testCases := []struct {
		name            string
		mutate          func(*Account)
		isErrorExpected bool
	}{
		{name: "valid forgejo account"},
		{
			name: "valid github account without url",
			mutate: func(account *Account) {
				account.Provider = ProviderGitHub
				account.URL = ""
				account.SSHHost = "gh-paced"
			},
		},
		{
			name:            "unsupported provider",
			mutate:          func(account *Account) { account.Provider = "gitlab" },
			isErrorExpected: true,
		},
		{
			name:            "missing user",
			mutate:          func(account *Account) { account.User = "" },
			isErrorExpected: true,
		},
		{
			name:            "missing url",
			mutate:          func(account *Account) { account.URL = "" },
			isErrorExpected: true,
		},
		{
			name:            "invalid url scheme",
			mutate:          func(account *Account) { account.URL = "git.example.com" },
			isErrorExpected: true,
		},
		{
			name:            "invalid url host",
			mutate:          func(account *Account) { account.URL = "https://" },
			isErrorExpected: true,
		},
		{
			name:            "missing ssh host",
			mutate:          func(account *Account) { account.SSHHost = "" },
			isErrorExpected: true,
		},
		{
			name:            "missing api key",
			mutate:          func(account *Account) { account.APIKey = "" },
			isErrorExpected: true,
		},
		{
			name:            "missing directory",
			mutate:          func(account *Account) { account.Directory = "" },
			isErrorExpected: true,
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			account := createValidForgejoAccount()
			if testCase.mutate != nil {
				testCase.mutate(&account)
			}

			err := account.Validate()
			if testCase.isErrorExpected && err == nil {
				subtest.Fatal("expected error")
			}
			if !testCase.isErrorExpected && err != nil {
				subtest.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func createValidForgejoAccount() Account {
	return Account{
		Provider:  ProviderForgejo,
		URL:       "https://git.example.com",
		User:      "paced",
		SSHHost:   "fj-paced",
		APIKey:    "secret",
		Directory: "~/projects/paced",
	}
}
