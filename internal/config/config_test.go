package config

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/paced/fullclone/internal/account"
)

const looseFilePermission = 0o644

func TestSaveFile(test *testing.T) {
	test.Run("creates nested config file", func(subtest *testing.T) {
		path := filepath.Join(subtest.TempDir(), "nested", "config.json")
		accounts := createTestAccounts()

		if err := saveFile(path, accounts); err != nil {
			subtest.Fatal(err)
		}

		assertConfigFileMode(subtest, path)
	})

	test.Run("tightens permissions on existing file", func(subtest *testing.T) {
		path := filepath.Join(subtest.TempDir(), "config.json")
		if err := os.WriteFile(
			path,
			[]byte("[]"),
			looseFilePermission,
		); err != nil {
			subtest.Fatal(err)
		}
		if err := os.Chmod(path, looseFilePermission); err != nil {
			subtest.Fatal(err)
		}

		if err := saveFile(path, nil); err != nil {
			subtest.Fatal(err)
		}

		assertConfigFileMode(subtest, path)

		contents, err := os.ReadFile(path)
		if err != nil {
			subtest.Fatal(err)
		}

		if string(contents) != "[]\n" {
			subtest.Errorf("content = %q, want %q", string(contents), "[]\n")
		}
	})
}

func TestLoadFile(test *testing.T) {
	test.Run("loads saved accounts", func(subtest *testing.T) {
		path := filepath.Join(subtest.TempDir(), "config.json")
		accounts := createTestAccounts()
		if err := saveFile(path, accounts); err != nil {
			subtest.Fatal(err)
		}

		loadedAccounts, err := loadFile(path)
		if err != nil {
			subtest.Fatal(err)
		}

		if !reflect.DeepEqual(loadedAccounts, accounts) {
			subtest.Errorf("loaded %+v, want %+v", loadedAccounts, accounts)
		}
	})

	test.Run("missing file returns empty config", func(subtest *testing.T) {
		loadedAccounts, err := loadFile(
			filepath.Join(subtest.TempDir(), "missing.json"),
		)
		if err != nil {
			subtest.Fatal(err)
		}

		if loadedAccounts != nil {
			subtest.Fatalf("got %+v, want nil", loadedAccounts)
		}
	})

	test.Run("rejects invalid accounts", func(subtest *testing.T) {
		path := filepath.Join(subtest.TempDir(), "config.json")
		contents := `[{
		"provider": "gitlab",
		"user": "paced",
		"ssh-host": "gh-paced",
		"api_key": "secret",
		"directory": "~/projects/paced"
	}]`

		if err := os.WriteFile(
			path,
			[]byte(contents),
			configFilePermission,
		); err != nil {
			subtest.Fatal(err)
		}

		if _, err := loadFile(path); err == nil {
			subtest.Fatal("expected error")
		}
	})
}

func TestResolvePath(test *testing.T) {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		test.Skip(err)
	}

	expected := filepath.Join(
		configDirectory,
		ConfigDirectoryName,
		ConfigFileName,
	)
	actual, err := ResolvePath()
	if err != nil {
		test.Fatal(err)
	}

	if actual != expected {
		test.Errorf("got %q, want %q", actual, expected)
	}
}

func createTestAccounts() []account.Account {
	return []account.Account{
		{
			Provider:  account.ProviderGitHub,
			User:      "paced",
			SSHHost:   "gh-paced",
			APIKey:    "secret",
			Directory: "~/projects/paced",
		},
		{
			Provider:  account.ProviderForgejo,
			URL:       "https://git.example.com",
			User:      "paced",
			SSHHost:   "fj-paced",
			APIKey:    "secret2",
			Directory: "~/projects/paced",
		},
	}
}

func assertConfigFileMode(test *testing.T, path string) {
	test.Helper()

	fileInfo, err := os.Stat(path)
	if err != nil {
		test.Fatal(err)
	}

	if runtime.GOOS == "windows" {
		return
	}

	actualMode := fileInfo.Mode().Perm()
	if actualMode != configFilePermission {
		test.Errorf("mode = %o, want %o", actualMode, configFilePermission)
	}
}
