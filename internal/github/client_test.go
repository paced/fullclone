package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	testAPIKey = "secret"
	testPages  = "1,2"
)

func TestListRepositories(test *testing.T) {
	test.Run("lists repositories excluding archived and skipped", func(subtest *testing.T) {
		var pages []string
		server := httptest.NewServer(http.HandlerFunc(func(
			writer http.ResponseWriter,
			request *http.Request,
		) {
			if request.URL.Path != "/user/repos" {
				subtest.Errorf(
					"path = %q, want %q",
					request.URL.Path,
					"/user/repos",
				)
			}

			actualAuthorization := request.Header.Get("Authorization")
			if actualAuthorization != "Bearer "+testAPIKey {
				subtest.Errorf(
					"Authorization = %q, want %q",
					actualAuthorization,
					"Bearer "+testAPIKey,
				)
			}

			page := request.URL.Query().Get("page")
			pages = append(pages, page)

			switch page {
			case "1":
				_, _ = writer.Write([]byte(
					`[{"name":"active","full_name":"paced/active",` +
						`"topics":["go"]},` +
						`{"name":"archived","full_name":"paced/archived",` +
						`"archived":true},` +
						`{"name":"skipped","full_name":"paced/skipped",` +
						`"topics":["skip"]},` +
						`{"name":"skipped-full","full_name":"paced/skipped-full",` +
						`"topics":["skip-fullclone"]}]`,
				))
			case "2":
				_, _ = writer.Write([]byte(`[]`))
			default:
				subtest.Errorf("unexpected page %q", page)
			}
		}))
		defer server.Close()

		client := New(server.URL, testAPIKey)
		repositories, err := client.ListRepositories(context.Background())
		if err != nil {
			subtest.Fatal(err)
		}

		if len(repositories) != 1 ||
			repositories[0].Name != "active" ||
			repositories[0].FullName != "paced/active" {
			subtest.Fatalf("repositories = %+v", repositories)
		}

		if strings.Join(pages, ",") != testPages {
			subtest.Errorf("pages = %v, want [1 2]", pages)
		}
	})

	test.Run("reports api errors", func(subtest *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(
			writer http.ResponseWriter,
			request *http.Request,
		) {
			writer.WriteHeader(http.StatusUnauthorized)
			_, _ = writer.Write([]byte(`{"message":"bad credentials"}`))
		}))
		defer server.Close()

		client := New(server.URL, testAPIKey)
		_, err := client.ListRepositories(context.Background())
		if err == nil {
			subtest.Fatal("expected error")
		}

		if !strings.Contains(err.Error(), "401") ||
			!strings.Contains(err.Error(), "bad credentials") {
			subtest.Fatalf("error = %v", err)
		}
	})
}
