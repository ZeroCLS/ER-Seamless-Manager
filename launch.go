package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
)

func (m *manager) launch() (string, error) {
	launcher := filepath.Join(m.game, launcherName)
	switch runtime.GOOS {
	case "windows":
		command := exec.Command(launcher)
		command.Dir = m.game
		if err := command.Start(); err != nil {
			return "", fmt.Errorf("start Seamless Co-op: %w", err)
		}
		go func() { _ = command.Wait() }()
		return "Started the Seamless Co-op launcher.", nil
	case "linux":
		for _, profile := range m.state().Profiles {
			if id := steamShortcutID(profile, launcher); id != 0 {
				gameID := uint64(id)<<32 | 0x02000000
				if err := exec.Command("gio", "open", fmt.Sprintf("steam://rungameid/%d", gameID)).Run(); err != nil {
					return "", fmt.Errorf("open the Seamless Co-op shortcut in Steam: %w", err)
				}
				return "Asked Steam to launch Seamless Co-op.", nil
			}
		}
		return "", fmt.Errorf("set up the Steam shortcut and choose Proton before launching")
	default:
		return "", fmt.Errorf("launching is supported on Windows and Linux")
	}
}
