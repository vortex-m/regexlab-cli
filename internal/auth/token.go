package auth

import (
	"fmt"
	"os"
	"path/filepath"
)

func tokenPath() (string, error) {

	home, err := os.UserHomeDir()

	if err != nil {
		return "", fmt.Errorf(
			"failed to find user home directory: %w",
			err,
		)
	}

	return filepath.Join(
		home,
		".regexlab",
		"token",
	), nil
}

func SaveToken(token string) error {

	path, err := tokenPath()

	if err != nil {
		return err
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf(
			"failed to create token directory: %w",
			err,
		)
	}

	if err := os.WriteFile(
		path,
		[]byte(token),
		0600,
	); err != nil {
		return fmt.Errorf(
			"failed to save token: %w",
			err,
		)
	}

	return nil
}

func LoadToken() (string, error) {

	path, err := tokenPath()

	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)

	if err != nil {

		if os.IsNotExist(err) {
			return "", nil
		}

		return "", fmt.Errorf(
			"failed to read token: %w",
			err,
		)
	}

	return string(data), nil
}

func DeleteToken() error {

	path, err := tokenPath()

	if err != nil {
		return err
	}

	if err := os.Remove(path); err != nil {

		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf(
			"failed to delete token: %w",
			err,
		)
	}

	return nil
}
