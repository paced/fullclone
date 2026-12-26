package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/paced/fullclone/internal/account"
	"github.com/paced/fullclone/internal/path"
)

const (
	ConfigDirectoryName = "fullclone"
	ConfigFileName      = "config.json"

	configDirectoryPermission = 0o700
	configFilePermission      = 0o600
	configIndent              = "  "
)

func ResolvePath() (string, error) {
	return path.ResolvePath(ConfigDirectoryName, ConfigFileName)
}

func Load() ([]account.Account, error) {
	configPath, err := ResolvePath()
	if err != nil {
		return nil, err
	}

	return loadFile(configPath)
}

func Save(accounts []account.Account) error {
	configPath, err := ResolvePath()
	if err != nil {
		return err
	}

	return saveFile(configPath, accounts)
}

func loadFile(filePath string) ([]account.Account, error) {
	contents, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", filePath, err)
	}

	var accounts []account.Account
	if err := json.Unmarshal(contents, &accounts); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", filePath, err)
	}

	if err := validateAccounts(accounts); err != nil {
		return nil, fmt.Errorf("validate config %s: %w", filePath, err)
	}

	return accounts, nil
}

func saveFile(filePath string, accounts []account.Account) error {
	if accounts == nil {
		accounts = []account.Account{}
	}

	encodedConfig, err := json.MarshalIndent(accounts, "", configIndent)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	encodedConfig = append(encodedConfig, '\n')

	if err := os.MkdirAll(filepath.Dir(filePath), configDirectoryPermission); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	configFile, err := os.OpenFile(
		filePath,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
		configFilePermission,
	)
	if err != nil {
		return fmt.Errorf("open config %s: %w", filePath, err)
	}

	if err := configFile.Chmod(configFilePermission); err != nil {
		configFile.Close()

		return fmt.Errorf("set config permissions: %w", err)
	}

	if _, err := configFile.Write(encodedConfig); err != nil {
		configFile.Close()

		return fmt.Errorf("write config %s: %w", filePath, err)
	}

	if err := configFile.Close(); err != nil {
		return fmt.Errorf("close config %s: %w", filePath, err)
	}

	return nil
}
