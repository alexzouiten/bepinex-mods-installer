package main

import (
	"archive/zip"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	modsURL     = "https://zouizoui.ovh/mods"
	tmpModsName = "mods.zip"
)

var errNoMods = errors.New("aucun mod trouvé")

func main() {
	lethal := flag.Bool("lethal", false, "Synchronise les mods de Lethal Company")
	peak := flag.Bool("peak", false, "Synchronise les mods de PEAK")
	repo := flag.Bool("repo", false, "Synchronise les mods de R.E.P.O.")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "bepinex-mod-updater : synchronise les mods installés pour le jeu Unity spécifié")
		fmt.Fprintln(os.Stderr, "Usage : bepinex-mod-updater (--lethal | --peak | --repo)")
	}
	flag.Parse()

	var selected []string
	for name, set := range map[string]bool{"lethal": *lethal, "peak": *peak, "repo": *repo} {
		if set {
			selected = append(selected, name)
		}
	}
	if len(selected) != 1 {
		fmt.Fprintln(os.Stderr, "erreur : il faut spécifier exactement un jeu parmi --lethal, --peak, --repo")
		flag.Usage()
		os.Exit(2)
	}

	if err := run(selected[0]); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}

func run(game string) error {
	installPath, err := gameInstallPathByName(game)
	if err != nil {
		return err
	}
	gameModsURL := strings.TrimRight(modsURL, "/") + "/" + game + ".zip"

	fmt.Printf("%s est installé dans le dossier \"%s\"\n", game, installPath)
	fmt.Printf("Le lien pour dl les mods de %s est \"%s\"\n", game, gameModsURL)

	zipPath := filepath.Join(installPath, tmpModsName)

	if err := download(gameModsURL, zipPath); err != nil {
		if errors.Is(err, errNoMods) {
			fmt.Printf("Aucun mod n'a été trouvé pour %s\n", game)
			return nil
		}
		return fmt.Errorf("téléchargement : %w", err)
	}
	// Make sure the temp file is removed even if extraction fails.
	defer os.Remove(zipPath)
	fmt.Printf("Les mods ont été téléchargés dans le fichier \"%s\"\n", tmpModsName)

	bepinexDir := filepath.Join(installPath, "BepInEx")
	if _, err := os.Stat(bepinexDir); err == nil {
		if err := os.RemoveAll(bepinexDir); err != nil {
			return fmt.Errorf("suppression de BepInEx : %w", err)
		}
		fmt.Println("Dossier BepInEx supprimé")
	}

	for _, name := range []string{"doorstop_config.ini", "winhttp.dll"} {
		err := os.Remove(filepath.Join(installPath, name))
		if err == nil {
			fmt.Printf("\"%s\" supprimé\n", name)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("suppression de %s : %w", name, err)
		}
	}

	if err := unzip(zipPath, installPath); err != nil {
		return fmt.Errorf("extraction : %w", err)
	}
	fmt.Printf("\"%s\" extrait\n", tmpModsName)

	if err := os.Remove(zipPath); err != nil {
		return fmt.Errorf("suppression de %s : %w", tmpModsName, err)
	}
	fmt.Printf("\"%s\" supprimé\n", tmpModsName)

	fmt.Printf("Synchro des mods pour %s terminée\n", game)
	return nil
}

func download(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return errNoMods
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return fmt.Errorf("statut HTTP %s", resp.Status)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, resp.Body); err != nil {
		out.Close()
		os.Remove(dest)
		return err
	}
	return out.Close()
}

func unzip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	destDir = filepath.Clean(destDir)

	for _, f := range r.File {
		target := filepath.Join(destDir, f.Name)

		// Zip-slip protection
		if target != destDir && !strings.HasPrefix(target, destDir+string(os.PathSeparator)) {
			return fmt.Errorf("chemin invalide dans l'archive : %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := extractFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(f *zip.File, target string) error {
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return err
	}
	return dst.Close()
}
