package github

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/provider"
)

const (
	DefaultBaseURL = "https://api.github.com"

	apiVersion       = "2022-11-28"
	repositoriesPath = "/user/repos"
	affiliation      = "owner,collaborator,organization_member"
	perPage          = 100
	accept           = "application/vnd.github+json"
	authScheme       = "Bearer "
	httpTimeout      = 60 * time.Second
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func New(baseURL, apiKey string) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: httpTimeout},
	}
}

func (client *Client) ListRepositories(
	ctx context.Context,
) ([]provider.Repository, error) {
	return provider.PaginateRepositories(
		client.httpClient,
		account.ProviderGitHub,
		func(page int) (*http.Request, error) {
			request, err := http.NewRequestWithContext(
				ctx,
				http.MethodGet,
				client.buildPageURL(page),
				nil,
			)
			if err != nil {
				return nil, err
			}

			request.Header.Set("Accept", accept)
			request.Header.Set("Authorization", authScheme+client.apiKey)
			request.Header.Set("X-GitHub-Api-Version", apiVersion)
			request.Header.Set("User-Agent", provider.UserAgent)

			return request, nil
		},
	)
}

func (client *Client) buildPageURL(page int) string {
	query := url.Values{}
	query.Set("per_page", strconv.Itoa(perPage))
	query.Set("page", strconv.Itoa(page))
	query.Set("affiliation", affiliation)
	query.Set("sort", "full_name")

	return client.baseURL + repositoriesPath + "?" + query.Encode()
}
