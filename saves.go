package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const vanillaSave = "ER0000.sl2"

var saveExtension = regexp.MustCompile(`^[A-Za-z0-9]{1,120}$`)

type saveCopy struct {
	Source, Destination string
	Replace             bool
}

func coOpSaveName(options []option) (string, error) {
	ext := "co2"
	for _, option := range options {
		if option.ID == "save.save_file_extension" {
			ext = option.Value
		}
	}
	if !saveExtension.MatchString(ext) || strings.EqualFold(ext, "sl2") {
		return "", fmt.Errorf("Set a separate alphanumeric save file extension in Mod settings (default: co2).")
	}
	return "ER0000." + ext, nil
}

func saveAccounts(root string) []string {
	entries, _ := os.ReadDir(root)
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() && numeric.MatchString(entry.Name()) {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}
	return dirs
}

func windowsSaveCopies(appData, name string) []saveCopy {
	if appData == "" {
		return nil
	}
	var copies []saveCopy
	for _, account := range saveAccounts(filepath.Join(appData, "EldenRing")) {
		source := filepath.Join(account, vanillaSave)
		if regular(source) {
			target := filepath.Join(account, name)
			copies = append(copies, saveCopy{source, target, exists(target)})
		}
	}
	return copies
}

func compatRoots(roots []string, game string) []string {
	var candidates []string
	for _, root := range roots {
		for _, library := range steamLibraries(root) {
			candidates = append(candidates, filepath.Join(library, "steamapps", "compatdata"))
		}
	}
	apps := filepath.Dir(filepath.Dir(filepath.Dir(game)))
	if filepath.Base(apps) == "steamapps" {
		candidates = append(candidates, filepath.Join(apps, "compatdata"))
	}
	var found []string
	seen := map[string]bool{}
	for _, candidate := range candidates {
		resolved, err := filepath.EvalSymlinks(candidate)
		if err == nil && !seen[resolved] {
			found = append(found, resolved)
			seen[resolved] = true
		}
	}
	return found
}

func protonSaveAccounts(prefix string) []string {
	users := filepath.Join(prefix, "pfx", "drive_c", "users")
	entries, _ := os.ReadDir(users)
	var accounts []string
	for _, entry := range entries {
		accounts = append(accounts, saveAccounts(filepath.Join(users, entry.Name(), "AppData", "Roaming", "EldenRing"))...)
	}
	return accounts
}

func linuxSaveCopies(roots []string, name string) ([]saveCopy, bool) {
	var sources, targets []string
	for _, root := range roots {
		for _, account := range protonSaveAccounts(filepath.Join(root, appID)) {
			if regular(filepath.Join(account, vanillaSave)) {
				sources = append(sources, account)
			}
		}
		prefixes, _ := os.ReadDir(root)
		for _, prefix := range prefixes {
			if !numeric.MatchString(prefix.Name()) {
				continue
			}
			for _, account := range protonSaveAccounts(filepath.Join(root, prefix.Name())) {
				if regular(filepath.Join(account, name)) {
					targets = append(targets, account)
				}
			}
		}
	}
	var copies []saveCopy
	seen := map[saveCopy]bool{}
	for _, source := range sources {
		for _, target := range targets {
			if filepath.Base(source) != filepath.Base(target) {
				continue
			}
			from, err := filepath.EvalSymlinks(filepath.Join(source, vanillaSave))
			if err != nil {
				continue
			}
			// Resolve the directory only. An existing save symlink is never overwritten.
			dir, err := filepath.EvalSymlinks(target)
			if err != nil {
				continue
			}
			pair := saveCopy{from, filepath.Join(dir, name), true}
			if !seen[pair] {
				copies = append(copies, pair)
				seen[pair] = true
			}
		}
	}
	return copies, len(sources) > 0
}

func availableSaveCopies(game string, roots []string, options []option) ([]saveCopy, string) {
	name, err := coOpSaveName(options)
	if err != nil {
		return nil, err.Error()
	}
	if runtime.GOOS == "windows" {
		copies := windowsSaveCopies(os.Getenv("APPDATA"), name)
		if len(copies) > 0 {
			return copies, ""
		}
	} else {
		copies, hasVanilla := linuxSaveCopies(compatRoots(roots, game), name)
		if len(copies) > 0 {
			return copies, ""
		}
		if hasVanilla {
			return nil, "Launch Seamless Co-op to the main menu with the same Steam account, then exit and rescan."
		}
	}
	return nil, "No vanilla ER0000.sl2 save found. Launch vanilla Elden Ring and create a character, then exit and rescan."
}

func copySave(pair saveCopy, allowReplace bool) (string, error) {
	source, err := os.Stat(pair.Source)
	if err != nil {
		return "", err
	}
	if !source.Mode().IsRegular() || source.Size() == 0 {
		return "", fmt.Errorf("the vanilla save must be a nonempty regular file")
	}
	data, err := os.ReadFile(pair.Source)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", fmt.Errorf("the vanilla save became empty while reading")
	}
	target, err := os.Lstat(pair.Destination)
	if os.IsNotExist(err) {
		return "", writeNewSave(pair.Destination, data)
	}
	if err != nil {
		return "", err
	}
	if !allowReplace {
		return "", fmt.Errorf("a co-op save already exists; rescan and confirm replacement")
	}
	if !target.Mode().IsRegular() || os.SameFile(source, target) {
		return "", fmt.Errorf("the co-op target must be a separate regular file")
	}
	previous, err := os.ReadFile(pair.Destination)
	if err != nil {
		return "", err
	}
	backup, err := os.CreateTemp(filepath.Dir(pair.Destination), filepath.Base(pair.Destination)+".backup-*")
	if err != nil {
		return "", err
	}
	_, writeErr := backup.Write(previous)
	if writeErr == nil {
		writeErr = backup.Sync()
	}
	closeErr := backup.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(backup.Name())
		if writeErr != nil {
			return "", writeErr
		}
		return "", closeErr
	}
	if err := atomicWrite(pair.Destination, data, target.Mode().Perm()); err != nil {
		return "", fmt.Errorf("replace co-op save: %w (backup: %s)", err, backup.Name())
	}
	return backup.Name(), nil
}

func writeNewSave(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(path)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}
