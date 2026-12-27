package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type manager struct {
	game    string
	roots   []string
	release release
}

type state struct {
	Flatpak                                                                         bool
	SaveCopies                                                                      []saveCopy
	SaveHelp                                                                        string
	Game, Status, Installed, Latest, ReleaseTitle, Platform, SettingsError, Profile string
	Games, Profiles                                                                 []string
	Settings                                                                        []option
}

func (m *manager) state() state {
	s := state{Flatpak: inFlatpak(), Game: m.game, Platform: runtime.GOOS, Latest: m.release.Tag, ReleaseTitle: m.release.Title}
	roots := m.roots
	for _, game := range discover(m.roots) {
		s.Games = append(s.Games, game.Dir)
		if game.Dir == m.game {
			roots = []string{game.Steam}
		}
	}
	s.Profiles = steamProfiles(roots)
	if len(s.Profiles) == 1 {
		s.Profile = s.Profiles[0]
	}
	if m.game == "" {
		s.Status = "Select Elden Ring’s Game folder"
		return s
	}
	switch {
	case complete(m.game):
		s.Status = "Installed"
		s.Installed = installedTag(m.game)
	case regular(filepath.Join(m.game, "launch_elden_ring_seamlesscoop.exe")):
		s.Status = "Legacy installation found"
	case regular(filepath.Join(m.game, launcherName)) || exists(filepath.Join(m.game, modDir)):
		s.Status = "Incomplete installation"
	default:
		s.Status = "Ready to install"
	}
	data, err := os.ReadFile(filepath.Join(m.game, modDir, settingsName))
	if err == nil {
		s.Settings = parseINI(string(data))
	} else if !os.IsNotExist(err) {
		s.SettingsError = err.Error()
	}
	if s.Status == "Installed" && s.SettingsError == "" {
		s.SaveCopies, s.SaveHelp = availableSaveCopies(m.game, roots, s.Settings)
	} else {
		s.SaveHelp = "Install Seamless Co-op and make sure its settings file is readable."
	}
	return s
}

func inFlatpak() bool {
	return runtime.GOOS == "linux" && regular("/.flatpak-info")
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

type request struct {
	Action, Path, Tag        string
	Password                 string
	Source                   string
	Replace, ConfirmedClosed bool
	Values                   map[string]string
}

func (m *manager) act(req request) (string, error) {
	switch req.Action {
	case "rescan-saves":
		return "", nil
	case "select":
		folder := strings.Trim(strings.TrimSpace(req.Path), `"`)
		if folder == "" {
			return "", fmt.Errorf("enter the Elden Ring Game folder")
		}
		if regular(filepath.Join(folder, "Game", "eldenring.exe")) {
			folder = filepath.Join(folder, "Game")
		}
		folder, err := filepath.EvalSymlinks(folder)
		if err != nil {
			return "", err
		}
		folder, err = filepath.Abs(folder)
		if err != nil {
			return "", err
		}
		if !regular(filepath.Join(folder, "eldenring.exe")) {
			return "", fmt.Errorf("the folder must contain eldenring.exe")
		}
		m.game = folder
		return "", nil
	case "check":
		rel, err := latest()
		if err != nil {
			return "", err
		}
		m.release = rel
		if complete(m.game) {
			switch tag := installedTag(m.game); tag {
			case rel.Tag:
				return "The installed version matches the upstream release.", nil
			case "":
				return "The installed version is unknown. Review the upstream release before replacing it.", nil
			default:
				return "The upstream release differs from the installed version (" + tag + ").", nil
			}
		}
		return "Checked the upstream GitHub release.", nil
	}
	if m.game == "" || !regular(filepath.Join(m.game, "eldenring.exe")) {
		return "", fmt.Errorf("select an Elden Ring Game folder first")
	}
	switch req.Action {
	case "install":
		if req.Tag == "" || req.Tag != m.release.Tag {
			return "", fmt.Errorf("check the release before installing")
		}
		return install(m.game, m.release)
	case "launch":
		if !complete(m.game) {
			return "", fmt.Errorf("install Seamless Co-op first")
		}
		if err := saveCoopPassword(filepath.Join(m.game, modDir, settingsName), req.Password); err != nil {
			return "", err
		}
		return m.launch()
	case "shortcut":
		if inFlatpak() && !req.ConfirmedClosed {
			return "", fmt.Errorf("fully exit Steam and confirm it is closed before adding a shortcut")
		}
		for _, profile := range m.state().Profiles {
			if req.Path == profile {
				return addShortcut(profile, m.game)
			}
		}
		return "", fmt.Errorf("select a Steam account")
	case "copy-save":
		if inFlatpak() && !req.ConfirmedClosed {
			return "", fmt.Errorf("exit Elden Ring and confirm it is closed before copying saves")
		}
		for _, pair := range m.state().SaveCopies {
			if req.Source != pair.Source || req.Path != pair.Destination {
				continue
			}
			running, err := processRunning("eldenring.exe")
			if err != nil {
				return "", fmt.Errorf("check whether Elden Ring is running: %w", err)
			}
			if running {
				return "", fmt.Errorf("exit Elden Ring before copying saves")
			}
			backup, err := copySave(pair, req.Replace && pair.Replace)
			if err != nil {
				return "", err
			}
			message := "Copied vanilla characters to " + pair.Destination
			if backup != "" {
				message += ". Previous co-op save backed up to " + backup
			}
			return message, nil
		}
		return "", fmt.Errorf("save paths changed; rescan and choose a save again")
	case "save":
		path := filepath.Join(m.game, modDir, settingsName)
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		for _, value := range req.Values {
			if strings.ContainsAny(value, "\r\n\x00") {
				return "", fmt.Errorf("settings must be single-line values")
			}
		}
		if err := atomicWrite(path, []byte(withCoopPassword(editINI(string(data), req.Values), "")), 0600); err != nil {
			return "", err
		}
		return "Settings saved.", nil
	default:
		return "", fmt.Errorf("unknown action")
	}
}

func saveCoopPassword(path, password string) error {
	if strings.ContainsAny(password, "\r\n\x00") {
		return fmt.Errorf("the co-op password must be a single-line value")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read co-op settings: %w", err)
	}
	updated := withCoopPassword(string(data), strings.TrimSpace(password))
	if updated == string(data) {
		return nil
	}
	if err := atomicWrite(path, []byte(updated), 0600); err != nil {
		return fmt.Errorf("save co-op password: %w", err)
	}
	return nil
}
