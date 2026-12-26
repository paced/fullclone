package provider

import "context"

type Client interface {
	ListRepositories(ctx context.Context) ([]Repository, error)
}
