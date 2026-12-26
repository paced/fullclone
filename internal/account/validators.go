package account

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func (account Account) Validate() error {
	switch account.Provider {
	case ProviderGitHub, ProviderForgejo:
	default:
		return fmt.Errorf(
			"unsupported provider %q (expected %q or %q)",
			account.Provider,
			ProviderGitHub,
			ProviderForgejo,
		)
	}

	if strings.TrimSpace(account.User) == "" {
		return errors.New("user is required")
	}

	if account.Provider == ProviderForgejo {
		if strings.TrimSpace(account.URL) == "" {
			return errors.New("url is required for forgejo")
		}

		if err := validateURL(account.URL); err != nil {
			return fmt.Errorf("invalid url: %w", err)
		}
	}

	if strings.TrimSpace(account.SSHHost) == "" {
		return errors.New("ssh-host is required")
	}

	if strings.TrimSpace(account.APIKey) == "" {
		return errors.New("api_key is required")
	}

	if strings.TrimSpace(account.Directory) == "" {
		return errors.New("directory is required")
	}

	return nil
}

func validateURL(rawURL string) error {
	parsedURL, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return err
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("must start with http:// or https://")
	}

	if parsedURL.Host == "" {
		return errors.New("missing host")
	}

	return nil
}
