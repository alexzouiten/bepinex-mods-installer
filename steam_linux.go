package main

import (
	"os"
	"path/filepath"
)

func steamPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "Steam"), nil
}
