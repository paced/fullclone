package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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
	userAgent        = "fullclone"
	httpTimeout      = 60 * time.Second

	firstPage      = 1
	maxPages       = 1000
	errorBodyLimit = 300

	skipTopic          = "skip"
	skipFullCloneTopic = "skip-fullclone"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type apiRepository struct {
	Name       string   `json:"name"`
	FullName   string   `json:"full_name"`
	IsArchived bool     `json:"archived"`
	Topics     []string `json:"topics"`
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
	var repositories []provider.Repository

	for page := firstPage; ; page++ {
		if page > maxPages {
			return nil, fmt.Errorf(
				"%s pagination limit exceeded",
				account.ProviderGitHub,
			)
		}

		request, err := client.buildPageRequest(ctx, page)
		if err != nil {
			return nil, err
		}

		pageRepositories, err := client.fetchPage(request)
		if err != nil {
			return nil, fmt.Errorf("list repositories: %w", err)
		}

		if len(pageRepositories) == 0 {
			break
		}

		repositories = appendRepositories(repositories, pageRepositories)
	}

	return repositories, nil
}

func (client *Client) buildPageRequest(
	ctx context.Context,
	page int,
) (*http.Request, error) {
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
	request.Header.Set("User-Agent", userAgent)

	return request, nil
}

func (client *Client) buildPageURL(page int) string {
	query := url.Values{}
	query.Set("per_page", strconv.Itoa(perPage))
	query.Set("page", strconv.Itoa(page))
	query.Set("affiliation", affiliation)
	query.Set("sort", "full_name")

	return client.baseURL + repositoriesPath + "?" + query.Encode()
}

func (client *Client) fetchPage(
	request *http.Request,
) ([]apiRepository, error) {
	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf(
			"API returned %s: %s",
			response.Status,
			formatErrorSnippet(responseBody),
		)
	}

	var repositories []apiRepository
	if err := json.Unmarshal(responseBody, &repositories); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return repositories, nil
}

func appendRepositories(
	repositories []provider.Repository,
	pageRepositories []apiRepository,
) []provider.Repository {
	for _, repository := range pageRepositories {
		if repository.IsArchived || isSkippedByTopic(repository.Topics) {
			continue
		}

		repositories = append(repositories, provider.Repository{
			Name:     repository.Name,
			FullName: repository.FullName,
		})
	}

	return repositories
}

func isSkippedByTopic(topics []string) bool {
	for _, topic := range topics {
		if topic == skipTopic || topic == skipFullCloneTopic {
			return true
		}
	}

	return false
}

func formatErrorSnippet(responseBody []byte) string {
	snippet := strings.Join(strings.Fields(string(responseBody)), " ")
	if snippet == "" {
		return "empty response"
	}

	if len(snippet) > errorBodyLimit {
		return snippet[:errorBodyLimit] + "..."
	}

	return snippet
}
