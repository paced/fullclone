package plan

import (
	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/provider"
)

type PlannedRepository struct {
	Account       account.Account
	Directory     string
	Repository    provider.Repository
	DirectoryName string
}
