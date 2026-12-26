package forgejo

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
	repositoriesPath = "/api/v1/user/repos"
	perPage          = 50
	accept           = "application/json"
	authScheme       = "token "
	httpTimeout      = 60 * time.Second
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func New(baseURL, apiKey string) *Client {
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
		account.ProviderForgejo,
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
			request.Header.Set("User-Agent", provider.UserAgent)

			return request, nil
		},
	)
}

func (client *Client) buildPageURL(page int) string {
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("limit", strconv.Itoa(perPage))

	return client.baseURL + repositoriesPath + "?" + query.Encode()
}
