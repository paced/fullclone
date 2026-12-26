package config

import (
	"reflect"
	"testing"

	"github.com/paced/fullclone/internal/account"
)

func TestUpsertAccount(test *testing.T) {
	existingAccount := account.Account{
		Provider: account.ProviderGitHub,
		User:     "paced",
		SSHHost:  "gh-paced",
		APIKey:   "old-secret",
	}

	test.Run("appends new account", func(subtest *testing.T) {
		updatedAccount := account.Account{
			Provider: account.ProviderForgejo,
			User:     "paced",
			SSHHost:  "fj-paced",
		}

		accounts := UpsertAccount([]account.Account{existingAccount}, updatedAccount)
		expected := []account.Account{existingAccount, updatedAccount}
		if !reflect.DeepEqual(accounts, expected) {
			subtest.Errorf("accounts = %+v, want %+v", accounts, expected)
		}
	})

	test.Run("replaces matching account", func(subtest *testing.T) {
		updatedAccount := existingAccount
		updatedAccount.APIKey = "new-secret"

		accounts := UpsertAccount([]account.Account{existingAccount}, updatedAccount)
		expected := []account.Account{updatedAccount}
		if !reflect.DeepEqual(accounts, expected) {
			subtest.Errorf("accounts = %+v, want %+v", accounts, expected)
		}
	})

	test.Run("appends account with different ssh host", func(subtest *testing.T) {
		updatedAccount := existingAccount
		updatedAccount.SSHHost = "gh-other"

		accounts := UpsertAccount([]account.Account{existingAccount}, updatedAccount)
		expected := []account.Account{existingAccount, updatedAccount}
		if !reflect.DeepEqual(accounts, expected) {
			subtest.Errorf("accounts = %+v, want %+v", accounts, expected)
		}
	})
}
