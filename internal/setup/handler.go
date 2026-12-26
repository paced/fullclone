package setup

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/paced/fullclone/internal/config"
)

func Run(input io.Reader, output io.Writer) error {
	configPath, err := config.ResolvePath()
	if err != nil {
		return err
	}

	accounts, err := config.Load()
	if err != nil {
		return err
	}

	if len(accounts) > 0 {
		fmt.Fprintf(
			output,
			"Loaded %d account(s) from %s\n",
			len(accounts),
			configPath,
		)
	}

	reader := buildInputReader(input, output)

	for {
		fmt.Fprintf(output, "\nAdding account %d\n", len(accounts)+1)

		accountConfig, err := collectAccount(reader, accounts)
		if err != nil {
			if errors.Is(err, io.EOF) {
				if len(accounts) == 0 {
					return errors.New("no account entered")
				}

				return nil
			}

			return err
		}

		accounts = config.UpsertAccount(accounts, accountConfig)
		if err := config.Save(accounts); err != nil {
			return err
		}

		fmt.Fprintf(
			output,
			"Saved %s account for %s to %s\n",
			accountConfig.Provider,
			accountConfig.User,
			configPath,
		)

		isAddingAnother, err := confirmAnother(reader)
		if err != nil {
			return err
		}

		if !isAddingAnother {
			return nil
		}
	}
}

func confirmAnother(reader *inputReader) (bool, error) {
	for {
		value, err := reader.read("Add another account? (y/N)", "")
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}

		switch strings.ToLower(value) {
		case "", "n", "no":
			return false, nil
		case "y", "yes":
			return true, nil
		default:
			fmt.Fprintln(reader.output, "Please answer y or n.")
		}
	}
}
