package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const appID = "1245620"
const shortcutName = "Elden Ring Seamless Co-op"

var vdfPair = regexp.MustCompile(`(?m)^\s*"([^"]+)"[ \t]+"((?:\\.|[^"\\])*)"`)
var numeric = regexp.MustCompile(`^[0-9]+$`)

func steamRoots() []string {
	home, _ := os.UserHomeDir()
	var candidates []string
	if runtime.GOOS == "windows" {
		for _, query := range [][]string{{`HKCU\Software\Valve\Steam`, "SteamPath"}, {`HKLM\Software\WOW6432Node\Valve\Steam`, "InstallPath"}} {
			out, _ := commandOutput("reg", "query", query[0], "/v", query[1])
			if _, path, ok := strings.Cut(string(out), "REG_SZ"); ok {
				candidates = append(candidates, strings.TrimSpace(path))
			}
		}
		for _, name := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			if dir := os.Getenv(name); dir != "" {
				candidates = append(candidates, filepath.Join(dir, "Steam"))
			}
		}
	} else {
		candidates = []string{
			filepath.Join(home, ".steam", "steam"), filepath.Join(home, ".steam", "root"),
			filepath.Join(home, ".local", "share", "Steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
			filepath.Join(home, "snap", "steam", "common", ".local", "share", "Steam"),
		}
		if data := os.Getenv("XDG_DATA_HOME"); data != "" {
			candidates = append(candidates, filepath.Join(data, "Steam"))
		}
	}
	var roots []string
	seen := map[string]bool{}
	for _, candidate := range candidates {
		path, err := filepath.EvalSymlinks(filepath.Clean(candidate))
		if err == nil && !seen[path] {
			seen[path] = true
			roots = append(roots, path)
		}
	}
	return roots
}

type gameLocation struct{ Dir, Steam string }

func steamLibraries(root string) []string {
	libraries := []string{root}
	data, _ := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
	for _, pair := range vdfPair.FindAllStringSubmatch(string(data), -1) {
		value := strings.ReplaceAll(pair[2], `\\`, `\`)
		if strings.EqualFold(pair[1], "path") || numeric.MatchString(pair[1]) && filepath.IsAbs(value) {
			libraries = append(libraries, value)
		}
	}
	return libraries
}

func discover(roots []string) []gameLocation {
	var games []gameLocation
	seen := map[string]bool{}
	for _, root := range roots {
		for _, library := range steamLibraries(root) {
			apps := filepath.Join(library, "steamapps")
			manifest, _ := os.ReadFile(filepath.Join(apps, "appmanifest_"+appID+".acf"))
			install := ""
			for _, pair := range vdfPair.FindAllStringSubmatch(string(manifest), -1) {
				if strings.EqualFold(pair[1], "installdir") {
					install = pair[2]
				}
			}
			if install == "" {
				install = "ELDEN RING"
			}
			game := filepath.Join(apps, "common", install, "Game")
			if canonical, err := filepath.EvalSymlinks(game); err == nil {
				game = canonical
			}
			if !seen[game] && regular(filepath.Join(game, "eldenring.exe")) {
				seen[game] = true
				games = append(games, gameLocation{game, root})
			}
		}
	}
	return games
}

func steamProfiles(roots []string) []string {
	var profiles []string
	for _, root := range roots {
		dirs, _ := os.ReadDir(filepath.Join(root, "userdata"))
		for _, dir := range dirs {
			if dir.IsDir() && numeric.MatchString(dir.Name()) && dir.Name() != "0" {
				config := filepath.Join(root, "userdata", dir.Name(), "config")
				if info, err := os.Stat(config); err == nil && info.IsDir() {
					profiles = append(profiles, config)
				}
			}
		}
	}
	sort.Strings(profiles)
	return profiles
}

func steamRunning() (bool, error) {
	return processRunning("steam")
}

func processRunning(name string) (bool, error) {
	if runtime.GOOS == "windows" {
		image := strings.TrimSuffix(name, ".exe") + ".exe"
		output, err := commandOutput("tasklist", "/FI", "IMAGENAME eq "+image, "/FO", "CSV", "/NH")
		return strings.Contains(strings.ToLower(string(output)), `"`+image+`"`), err
	}
	processes, err := os.ReadDir("/proc")
	if err != nil {
		return false, err
	}
	for _, proc := range processes {
		if !numeric.MatchString(proc.Name()) {
			continue
		}
		comm, _ := os.ReadFile(filepath.Join("/proc", proc.Name(), "comm"))
		if strings.EqualFold(strings.TrimSpace(string(comm)), name) {
			return true, nil
		}
	}
	return false, nil
}

// The client stores its non-Steam shortcuts in binary KeyValues.
type vdfField struct {
	kind       byte
	key, value string
	children   []vdfField
}

func cString(r *bytes.Reader) (string, error) {
	var b strings.Builder
	for {
		ch, err := r.ReadByte()
		if err != nil || ch == 0 {
			return b.String(), err
		}
		b.WriteByte(ch)
	}
}

func readVDF(r *bytes.Reader, depth int) ([]vdfField, error) {
	if depth > 32 {
		return nil, fmt.Errorf("shortcut file is nested too deeply")
	}
	var fields []vdfField
	for {
		kind, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if kind == 8 {
			return fields, nil
		}
		key, err := cString(r)
		if err != nil {
			return nil, err
		}
		field := vdfField{kind: kind, key: key}
		switch kind {
		case 0:
			field.children, err = readVDF(r, depth+1)
		case 1:
			field.value, err = cString(r)
		case 2, 3, 4, 6, 7, 10:
			size := 4
			if kind == 7 || kind == 10 {
				size = 8
			}
			data := make([]byte, size)
			_, err = io.ReadFull(r, data)
			field.value = string(data)
		default:
			return nil, fmt.Errorf("unsupported shortcut field type %d", kind)
		}
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
}

func writeVDF(b *bytes.Buffer, fields []vdfField) {
	for _, field := range fields {
		b.WriteByte(field.kind)
		b.WriteString(field.key)
		b.WriteByte(0)
		if field.kind == 0 {
			writeVDF(b, field.children)
			continue
		}
		b.WriteString(field.value)
		if field.kind == 1 {
			b.WriteByte(0)
		}
	}
	b.WriteByte(8)
}

func addShortcut(config, game string) (string, error) {
	running, err := steamRunning()
	if err != nil {
		return "", fmt.Errorf("check Steam process: %w", err)
	}
	if running {
		return "", fmt.Errorf("fully exit Steam, then try again")
	}
	if err := saveCoopPassword(filepath.Join(game, modDir, settingsName), ""); err != nil {
		return "", err
	}
	return writeShortcut(config, game)
}

func writeShortcut(config, game string) (string, error) {
	launcher := filepath.Join(game, launcherName)
	if !regular(launcher) {
		return "", fmt.Errorf("install the mod launcher first")
	}
	if strings.ContainsAny(launcher, "\"\r\n") {
		return "", fmt.Errorf("Steam cannot quote this launcher path")
	}

	path := filepath.Join(config, "shortcuts.vdf")
	root, data, err := readShortcuts(path)
	if err != nil {
		return "", err
	}

	exe := `"` + launcher + `"`
	id := crc32.ChecksumIEEE([]byte(exe+shortcutName)) | 0x80000000
	next := 0
	for _, entry := range root[0].children {
		if index, err := strconv.Atoi(entry.key); err == nil && index >= next {
			next = index + 1
		}
		for _, field := range entry.children {
			if !strings.EqualFold(field.key, "exe") {
				continue
			}
			existing := filepath.Clean(strings.Trim(field.value, `"`))
			if existing == launcher || runtime.GOOS == "windows" && strings.EqualFold(existing, launcher) {
				return "Steam shortcut already exists.", nil
			}
		}
		for _, field := range entry.children {
			if strings.EqualFold(field.key, "appid") && len(field.value) == 4 && binary.LittleEndian.Uint32([]byte(field.value)) == id {
				return "", fmt.Errorf("Steam shortcut ID collides with an existing entry")
			}
		}
	}
	str := func(key, value string) vdfField { return vdfField{kind: 1, key: key, value: value} }
	num := func(key string, value uint32) vdfField {
		return vdfField{kind: 2, key: key, value: string(binary.LittleEndian.AppendUint32(nil, value))}
	}
	root[0].children = append(root[0].children, vdfField{key: strconv.Itoa(next), children: []vdfField{
		num("appid", id), str("AppName", shortcutName), str("Exe", exe), str("StartDir", `"`+game+`"`),
		str("icon", ""), str("ShortcutPath", ""), str("LaunchOptions", ""), num("IsHidden", 0),
		num("AllowDesktopConfig", 1), num("AllowOverlay", 1), num("OpenVR", 0), num("Devkit", 0),
		str("DevkitGameID", ""), num("DevkitOverrideAppID", 0), num("LastPlayTime", 0), str("FlatpakAppID", ""), {key: "tags"},
	}})
	var out bytes.Buffer
	writeVDF(&out, root)
	if data != nil {
		backup, err := os.CreateTemp(config, "shortcuts.vdf.backup-*")
		if err != nil {
			return "", err
		}
		_, err = backup.Write(data)
		closeErr := backup.Close()
		if err != nil {
			return "", err
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	if err := atomicWrite(path, out.Bytes(), 0600); err != nil {
		return "", err
	}
	if runtime.GOOS == "linux" {
		return "Shortcut added. Restart Steam, open the shortcut’s Properties → Compatibility, and select a Proton version.", nil
	}
	return "Shortcut added. Restart Steam to see it in your library.", nil
}

func readShortcuts(path string) ([]vdfField, []byte, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []vdfField{{key: "shortcuts"}}, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	r := bytes.NewReader(data)
	root, err := readVDF(r, 0)
	if err != nil || r.Len() != 0 || len(root) != 1 || root[0].kind != 0 || !strings.EqualFold(root[0].key, "shortcuts") {
		return nil, nil, fmt.Errorf("could not read existing Steam shortcuts")
	}
	return root, data, nil
}

func steamShortcutID(profile, launcher string) uint32 {
	root, _, err := readShortcuts(filepath.Join(profile, "shortcuts.vdf"))
	if err != nil {
		return 0
	}
	for _, entry := range root[0].children {
		var target string
		var id uint32
		for _, field := range entry.children {
			switch strings.ToLower(field.key) {
			case "exe":
				target = filepath.Clean(strings.Trim(field.value, `"`))
			case "appid":
				if field.kind == 2 && len(field.value) == 4 {
					id = binary.LittleEndian.Uint32([]byte(field.value))
				}
			}
		}
		if target == launcher && id&0x80000000 != 0 {
			return id
		}
	}
	return 0
}
