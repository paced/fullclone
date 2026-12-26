package setup

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

type inputReader struct {
	input  *bufio.Reader
	output io.Writer
}

func buildInputReader(input io.Reader, output io.Writer) *inputReader {
	return &inputReader{
		input:  bufio.NewReader(input),
		output: output,
	}
}

func (reader *inputReader) read(
	label, defaultValue string,
) (string, error) {
	if defaultValue != "" {
		fmt.Fprintf(reader.output, "%s [%s]: ", label, defaultValue)
	} else {
		fmt.Fprintf(reader.output, "%s: ", label)
	}

	line, err := reader.input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	value := strings.TrimSpace(line)
	if value != "" {
		return value, nil
	}

	if defaultValue != "" {
		return defaultValue, nil
	}

	if errors.Is(err, io.EOF) {
		return "", io.EOF
	}

	return "", nil
}

func (reader *inputReader) readRequired(
	label, defaultValue string,
) (string, error) {
	for {
		value, err := reader.read(label, defaultValue)
		if err != nil {
			return "", err
		}

		if value != "" {
			return value, nil
		}

		fmt.Fprintln(reader.output, "A value is required.")
	}
}
