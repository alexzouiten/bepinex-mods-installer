//go:build !windows && !linux

package main

import "errors"

func steamPath() (string, error) {
	return "", errors.New("plateforme non supportée")
}
