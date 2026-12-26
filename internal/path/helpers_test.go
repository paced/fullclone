package path

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePath(test *testing.T) {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		test.Skip(err)
	}

	expected := filepath.Join(configDirectory, "fullclone", "config.json")
	actual, err := ResolvePath("fullclone", "config.json")
	if err != nil {
		test.Fatal(err)
	}

	if actual != expected {
		test.Errorf("got %q, want %q", actual, expected)
	}
}

func TestExpandHome(test *testing.T) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		test.Skip(err)
	}

	absolutePath := filepath.Join(test.TempDir(), "repos")
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "expands tilde path",
			input:    "~/projects/paced",
			expected: filepath.Join(homeDirectory, "projects", "paced"),
		},
		{
			name:     "expands bare tilde",
			input:    "~",
			expected: homeDirectory,
		},
		{
			name:     "keeps absolute path",
			input:    absolutePath,
			expected: absolutePath,
		},
		{
			name:     "keeps relative path",
			input:    "projects/paced",
			expected: "projects/paced",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			actual, err := ExpandHome(testCase.input)
			if err != nil {
				subtest.Fatal(err)
			}

			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}
