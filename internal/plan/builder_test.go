package plan

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/paced/fullclone/internal/account"
)

func TestBuild(test *testing.T) {
	test.Run("fetches and names repositories", func(subtest *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(
			writer http.ResponseWriter,
			request *http.Request,
		) {
			if request.URL.Query().Get("page") != "1" {
				_, _ = writer.Write([]byte(`[]`))

				return
			}

			_, _ = writer.Write([]byte(
				`[{"name":"dotfiles","full_name":"paced/dotfiles"},` +
					`{"name":"archived","full_name":"paced/archived",` +
					`"archived":true}]`,
			))
		}))
		defer server.Close()

		directory := subtest.TempDir()
		plannedRepositories, err := Build(
			context.Background(),
			[]account.Account{
				{
					Provider:  account.ProviderForgejo,
					URL:       server.URL,
					User:      "paced",
					Directory: directory,
				},
			},
			io.Discard,
		)
		if err != nil {
			subtest.Fatal(err)
		}

		if len(plannedRepositories) != 1 {
			subtest.Fatalf(
				"got %d repositories, want 1",
				len(plannedRepositories),
			)
		}

		plannedRepository := plannedRepositories[0]
		if plannedRepository.Directory != filepath.Clean(directory) {
			subtest.Errorf(
				"directory = %q, want %q",
				plannedRepository.Directory,
				filepath.Clean(directory),
			)
		}

		if plannedRepository.DirectoryName != "dotfiles" {
			subtest.Errorf(
				"directory name = %q, want %q",
				plannedRepository.DirectoryName,
				"dotfiles",
			)
		}
	})

	test.Run("reports unsupported provider", func(subtest *testing.T) {
		_, err := Build(
			context.Background(),
			[]account.Account{
				{
					Provider: "gitlab",
					User:     "paced",
				},
			},
			io.Discard,
		)
		if err == nil {
			subtest.Fatal("expected error")
		}
	})
}
