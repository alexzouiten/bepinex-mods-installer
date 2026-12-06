package main

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

func steamPath() (string, error) {
	key, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SOFTWARE\WOW6432Node\Valve\Steam`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return "", fmt.Errorf("ouverture de la clé de registre Steam : %w", err)
	}
	defer key.Close()

	path, _, err := key.GetStringValue("InstallPath")
	if err != nil {
		return "", fmt.Errorf("lecture de InstallPath : %w", err)
	}
	return path, nil
}
