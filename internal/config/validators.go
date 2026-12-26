package config

import (
	"fmt"

	"github.com/paced/fullclone/internal/account"
)

func validateAccounts(accounts []account.Account) error {
	for index, accountConfig := range accounts {
		if err := accountConfig.Validate(); err != nil {
			return fmt.Errorf(
				"account %d (%s): %w",
				index+1,
				accountConfig.User,
				err,
			)
		}
	}

	return nil
}
