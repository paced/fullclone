package setup

import (
	"io"
	"strings"
	"testing"
)

func TestConfirmAnother(test *testing.T) {
	testCases := []struct {
		name             string
		input            string
		isAddingExpected bool
	}{
		{name: "defaults to no", input: "\n", isAddingExpected: false},
		{name: "accepts yes", input: "yes\n", isAddingExpected: true},
		{
			name:             "retries after invalid answer",
			input:            "maybe\ny\n",
			isAddingExpected: true,
		},
		{name: "treats eof as no", input: "", isAddingExpected: false},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			reader := buildInputReader(
				strings.NewReader(testCase.input),
				io.Discard,
			)
			isAdding, err := confirmAnother(reader)
			if err != nil {
				subtest.Fatal(err)
			}

			if isAdding != testCase.isAddingExpected {
				subtest.Errorf(
					"got %t, want %t",
					isAdding,
					testCase.isAddingExpected,
				)
			}
		})
	}
}
