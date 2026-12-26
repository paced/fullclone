package path

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const homeDirectoryPrefix = "~"

func ResolvePath(directoryName, fileName string) (string, error) {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}

	return filepath.Join(configDirectory, directoryName, fileName), nil
}

func ExpandHome(inputPath string) (string, error) {
	if inputPath != homeDirectoryPrefix &&
		!strings.HasPrefix(inputPath, homeDirectoryPrefix+"/") &&
		!strings.HasPrefix(inputPath, homeDirectoryPrefix+string(os.PathSeparator)) {
		return inputPath, nil
	}

	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %q: %w", inputPath, err)
	}

	return filepath.Join(homeDirectory, strings.TrimPrefix(inputPath, homeDirectoryPrefix)), nil
}
