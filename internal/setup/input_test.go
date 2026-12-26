package setup

import (
	"io"
	"strings"
	"testing"
)

func TestReadRequired(test *testing.T) {
	testCases := []struct {
		name         string
		input        string
		defaultValue string
		expected     string
	}{
		{name: "accepts value", input: "value\n", expected: "value"},
		{
			name:     "retries after empty value",
			input:    "\nvalue\n",
			expected: "value",
		},
		{
			name:         "uses default value",
			input:        "\n",
			defaultValue: "fallback",
			expected:     "fallback",
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			reader := buildInputReader(
				strings.NewReader(testCase.input),
				io.Discard,
			)
			actual, err := reader.readRequired("Label", testCase.defaultValue)
			if err != nil {
				subtest.Fatal(err)
			}

			if actual != testCase.expected {
				subtest.Errorf("got %q, want %q", actual, testCase.expected)
			}
		})
	}
}
