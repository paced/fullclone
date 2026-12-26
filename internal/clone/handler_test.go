package clone

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/plan"
	"github.com/paced/fullclone/internal/provider"
)

const (
	testDirectoryPermission  = 0o755
	testExecutablePermission = 0o755
	fakeGitScript            = "#!/bin/sh\n" +
		"printf '%s\\n' \"$2\" \"$3\" >> \"$FAKE_GIT_LOG\"\n" +
		"mkdir -p \"$3\"\n"
)

func TestRun(test *testing.T) {
	if runtime.GOOS == "windows" {
		test.Skip("uses a sh script as fake git")
	}

	testAccount := account.Account{User: "paced", SSHHost: "gh-paced"}

	test.Run("clones missing repositories", func(subtest *testing.T) {
		environment := createCloneTestEnvironment(subtest)
		missingDirectory := filepath.Join(
			environment.repositoriesDirectory,
			"missing",
		)
		plannedRepository := createClonePlan(
			testAccount,
			environment.repositoriesDirectory,
			"missing",
		)

		runCloneRepositories(subtest, environment, plannedRepository)

		if _, err := os.Stat(missingDirectory); err != nil {
			subtest.Errorf("missing repository was not cloned: %v", err)
		}

		logContents := readLog(subtest, environment.logFilePath)
		if !strings.Contains(logContents, "git@gh-paced:paced/missing.git") {
			subtest.Errorf("git log missing clone URL:\n%s", logContents)
		}

		if !strings.Contains(
			environment.output.String(),
			"1 cloned, 0 skipped, 0 failed",
		) {
			subtest.Errorf("unexpected summary:\n%s", environment.output.String())
		}
	})

	test.Run("skips existing repositories", func(subtest *testing.T) {
		environment := createCloneTestEnvironment(subtest)
		existingDirectory := filepath.Join(
			environment.repositoriesDirectory,
			"existing",
		)
		if err := os.MkdirAll(
			existingDirectory,
			testDirectoryPermission,
		); err != nil {
			subtest.Fatal(err)
		}

		plannedRepository := createClonePlan(
			testAccount,
			environment.repositoriesDirectory,
			"existing",
		)
		runCloneRepositories(subtest, environment, plannedRepository)

		_, err := os.Stat(environment.logFilePath)
		if !errors.Is(err, os.ErrNotExist) {
			subtest.Errorf(
				"git should not run for existing repository, stat error = %v",
				err,
			)
		}

		if !strings.Contains(environment.output.String(), "skip ") {
			subtest.Errorf("unexpected output:\n%s", environment.output.String())
		}

		if !strings.Contains(
			environment.output.String(),
			"0 cloned, 1 skipped, 0 failed",
		) {
			subtest.Errorf("unexpected summary:\n%s", environment.output.String())
		}
	})
}

func runCloneRepositories(
	test *testing.T,
	environment *cloneTestEnvironment,
	plannedRepositories ...*plan.PlannedRepository,
) {
	test.Helper()

	if err := Run(
		context.Background(),
		plannedRepositories,
		&environment.output,
		&environment.errorOutput,
	); err != nil {
		test.Fatal(err)
	}
}

type cloneTestEnvironment struct {
	repositoriesDirectory string
	logFilePath           string
	output                bytes.Buffer
	errorOutput           bytes.Buffer
}

func createCloneTestEnvironment(test *testing.T) *cloneTestEnvironment {
	test.Helper()

	baseDirectory := test.TempDir()
	binaryDirectory := filepath.Join(baseDirectory, "bin")
	if err := os.MkdirAll(
		binaryDirectory,
		testDirectoryPermission,
	); err != nil {
		test.Fatal(err)
	}

	logFilePath := filepath.Join(baseDirectory, "git.log")
	test.Setenv("FAKE_GIT_LOG", logFilePath)

	gitExecutablePath := filepath.Join(binaryDirectory, "git")
	if err := os.WriteFile(
		gitExecutablePath,
		[]byte(fakeGitScript),
		testExecutablePermission,
	); err != nil {
		test.Fatal(err)
	}

	test.Setenv(
		"PATH",
		binaryDirectory+string(os.PathListSeparator)+os.Getenv("PATH"),
	)

	return &cloneTestEnvironment{
		repositoriesDirectory: filepath.Join(baseDirectory, "repos"),
		logFilePath:           logFilePath,
	}
}

func createClonePlan(
	accountConfig account.Account,
	directory, repositoryName string,
) *plan.PlannedRepository {
	return &plan.PlannedRepository{
		Account:   accountConfig,
		Directory: directory,
		Repository: provider.Repository{
			Name:     repositoryName,
			FullName: accountConfig.User + "/" + repositoryName,
		},
		DirectoryName: repositoryName,
	}
}

func readLog(test *testing.T, path string) string {
	test.Helper()

	contents, err := os.ReadFile(path)
	if err != nil {
		test.Fatal(err)
	}

	return string(contents)
}
