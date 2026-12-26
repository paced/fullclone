package config

import (
	"strings"
	"testing"
)

func TestValidateAccounts(test *testing.T) {
	test.Run("accepts valid accounts", func(subtest *testing.T) {
		if err := validateAccounts(createTestAccounts()); err != nil {
			subtest.Fatalf("unexpected error: %v", err)
		}
	})

	test.Run("reports invalid account by position", func(subtest *testing.T) {
		accounts := createTestAccounts()
		accounts[1].User = ""

		err := validateAccounts(accounts)
		if err == nil {
			subtest.Fatal("expected error")
		}

		if !strings.Contains(err.Error(), "account 2") {
			subtest.Errorf("error = %v", err)
		}
	})
}
