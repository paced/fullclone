package setup

import (
	"fmt"
	"strings"

	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/plan"
)

const defaultProjectsDirectory = "~/projects/"

func collectAccount(
	reader *inputReader,
	accounts []account.Account,
) (account.Account, error) {
	providerName, err := collectProvider(reader)
	if err != nil {
		return account.Account{}, err
	}

	user, err := reader.readRequired("User", "")
	if err != nil {
		return account.Account{}, err
	}

	var rawURL string
	if providerName == account.ProviderForgejo {
		rawURL, err = collectForgejoURL(reader, findLastForgejoURL(accounts))
		if err != nil {
			return account.Account{}, err
		}
	}

	defaultSSHHost := plan.BuildDefaultSSHHost(providerName, user)
	sshHost, err := reader.readRequired("SSH host", defaultSSHHost)
	if err != nil {
		return account.Account{}, err
	}

	apiKey, err := reader.readRequired("API key", "")
	if err != nil {
		return account.Account{}, err
	}

	directory, err := reader.readRequired(
		"Directory",
		defaultProjectsDirectory+user,
	)
	if err != nil {
		return account.Account{}, err
	}

	return account.Account{
		Provider:  providerName,
		URL:       rawURL,
		User:      user,
		SSHHost:   sshHost,
		APIKey:    apiKey,
		Directory: directory,
	}, nil
}

func collectProvider(reader *inputReader) (string, error) {
	for {
		value, err := reader.read("Provider (github/forgejo)", account.ProviderGitHub)
		if err != nil {
			return "", err
		}

		providerName := strings.ToLower(value)
		switch providerName {
		case account.ProviderGitHub, account.ProviderForgejo:
			return providerName, nil
		default:
			fmt.Fprintln(reader.output, "Provider must be github or forgejo.")
		}
	}
}

func collectForgejoURL(
	reader *inputReader,
	defaultURL string,
) (string, error) {
	value, err := reader.readRequired("URL", defaultURL)
	if err != nil {
		return "", err
	}

	return strings.TrimRight(value, "/"), nil
}

func findLastForgejoURL(accounts []account.Account) string {
	for index := len(accounts) - 1; index >= 0; index-- {
		if accounts[index].Provider == account.ProviderForgejo &&
			accounts[index].URL != "" {
			return accounts[index].URL
		}
	}

	return ""
}
