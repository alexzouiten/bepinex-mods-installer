package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/andygrunwald/vdf"
)

var steamIDs = map[string]string{
	"lethal": "1966720",
	"peak":   "3527290",
	"repo":   "3241660",
}

func gameID(name string) (string, error) {
	id, ok := steamIDs[name]
	if !ok {
		return "", fmt.Errorf("jeu inconnu : %q", name)
	}
	return id, nil
}

// getKey does a case-insensitive lookup in a parsed VDF map.
func getKey(m map[string]any, key string) (any, bool) {
	if v, ok := m[key]; ok {
		return v, true
	}
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v, true
		}
	}
	return nil, false
}

func getMap(m map[string]any, key string) (map[string]any, bool) {
	v, ok := getKey(m, key)
	if !ok {
		return nil, false
	}
	sub, ok := v.(map[string]any)
	return sub, ok
}

func getString(m map[string]any, key string) (string, bool) {
	v, ok := getKey(m, key)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func parseVDFFile(path string) (map[string]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return vdf.NewParser(f).Parse()
}

func gameLibraryPath(steamID, steamPath string) (string, error) {
	file := filepath.Join(steamPath, "steamapps", "libraryfolders.vdf")
	content, err := parseVDFFile(file)
	if err != nil {
		return "", fmt.Errorf("lecture de %s : %w", file, err)
	}

	folders, ok := getMap(content, "libraryfolders")
	if !ok {
		return "", fmt.Errorf("%s : clé \"libraryfolders\" introuvable", file)
	}

	for _, v := range folders {
		lib, ok := v.(map[string]any)
		if !ok {
			continue
		}
		apps, ok := getMap(lib, "apps")
		if !ok {
			continue
		}
		if _, found := apps[steamID]; found {
			if p, ok := getString(lib, "path"); ok {
				return filepath.Clean(p), nil
			}
		}
	}
	return "", fmt.Errorf("impossible de trouver la bibliothèque pour l'id steam %s", steamID)
}

func gameInstallDirName(steamID, libraryPath string) (string, error) {
	manifest := filepath.Join(libraryPath, "steamapps", fmt.Sprintf("appmanifest_%s.acf", steamID))
	content, err := parseVDFFile(manifest)
	if err != nil {
		return "", fmt.Errorf("lecture de %s : %w", manifest, err)
	}
	appState, ok := getMap(content, "AppState")
	if !ok {
		return "", fmt.Errorf("%s : clé \"AppState\" introuvable", manifest)
	}
	dir, ok := getString(appState, "installdir")
	if !ok {
		return "", fmt.Errorf("%s : clé \"installdir\" introuvable", manifest)
	}
	return dir, nil
}

func gameInstallPathByName(name string) (string, error) {
	id, err := gameID(name)
	if err != nil {
		return "", err
	}
	steamPath, err := steamPath()
	if err != nil {
		return "", err
	}
	libPath, err := gameLibraryPath(id, steamPath)
	if err != nil {
		return "", err
	}
	dirName, err := gameInstallDirName(id, libPath)
	if err != nil {
		return "", err
	}
	return filepath.Join(libPath, "steamapps", "common", dirName), nil
}
