package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type manager struct {
	mu      sync.Mutex
	game    string
	roots   []string
	release release
	token   string
}

type state struct {
	SaveCopies                                                                      []saveCopy
	SaveHelp                                                                        string
	Game, Status, Installed, Latest, ReleaseTitle, Platform, SettingsError, Profile string
	Games, Profiles                                                                 []string
	Settings                                                                        []option
}

func (m *manager) state() state {
	s := state{Game: m.game, Platform: runtime.GOOS, Latest: m.release.Tag, ReleaseTitle: m.release.Title}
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

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

type request struct {
	Action, Path, Tag string
	Source            string
	Replace           bool
	Values            map[string]string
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
	case "shortcut":
		for _, profile := range m.state().Profiles {
			if req.Path == profile {
				return addShortcut(profile, m.game)
			}
		}
		return "", fmt.Errorf("select a Steam account")
	case "copy-save":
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
		if err := atomicWrite(path, []byte(editINI(string(data), req.Values)), 0600); err != nil {
			return "", err
		}
		return "Settings saved.", nil
	default:
		return "", fmt.Errorf("unknown action")
	}
}

func (m *manager) api(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Manager-Token")), []byte(m.token)) != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var message, failure string
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var req request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		var err error
		message, err = m.act(req)
		if err != nil {
			failure = err.Error()
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		State          state
		Message, Error string
	}{m.state(), message, failure})
}

func main() {
	roots := steamRoots()
	m := manager{roots: roots, token: hex.EncodeToString(randomToken())}
	if games := discover(roots); len(games) > 0 {
		m.game = games[0].Dir
	}

	index := template.Must(template.ParseFS(assets, "web/index.html"))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := index.Execute(w, m.token); err != nil {
			log.Print(err)
		}
	})
	for _, name := range []string{"app.js", "style.css"} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, assets, "web/"+name)
		})
	}
	mux.HandleFunc("/api", m.api)

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	address := listener.Addr().String()
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address {
			http.Error(w, "Invalid host", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})}
	url := "http://" + address
	fmt.Println("Seamless Manager is running at", url)
	fmt.Println("Press Ctrl+C here to quit.")
	go func() {
		command := exec.Command("xdg-open", url)
		if runtime.GOOS == "windows" {
			command = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
		}
		if err := command.Run(); err != nil {
			log.Printf("Open %s in your browser.", url)
		}
	}()
	log.Fatal(server.Serve(listener))
}

func randomToken() []byte {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		log.Fatal(err)
	}
	return token
}
