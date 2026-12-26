package config

import "github.com/paced/fullclone/internal/account"

func UpsertAccount(
	accounts []account.Account,
	accountConfig account.Account,
) []account.Account {
	for index := range accounts {
		if accounts[index].Provider == accountConfig.Provider &&
			accounts[index].User == accountConfig.User &&
			accounts[index].SSHHost == accountConfig.SSHHost {
			accounts[index] = accountConfig

			return accounts
		}
	}

	return append(accounts, accountConfig)
}
