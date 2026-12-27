package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const launcherName = "ersc_launcher.exe"
const modDir = "SeamlessCoop"
const settingsName = "ersc_settings.ini"
const versionName = ".seamless-manager.json"
const releaseAPI = "https://api.github.com/repos/yuiamoroll/EldenRingSeamlessCoopRelease/releases/latest"
const maxArchive = 128 << 20

var client = &http.Client{Timeout: 90 * time.Second}

func regular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func complete(game string) bool {
	return regular(filepath.Join(game, launcherName)) &&
		regular(filepath.Join(game, modDir, "ersc.dll")) &&
		regular(filepath.Join(game, modDir, settingsName))
}

type installedVersion struct{ Tag, Launcher, DLL string }

func modHashes(game string) (installedVersion, error) {
	var version installedVersion
	for _, item := range []struct {
		name string
		dest *string
	}{
		{launcherName, &version.Launcher}, {filepath.Join(modDir, "ersc.dll"), &version.DLL},
	} {
		file, err := os.Open(filepath.Join(game, item.name))
		if err != nil {
			return version, err
		}
		hash := sha256.New()
		_, err = io.Copy(hash, file)
		file.Close()
		if err != nil {
			return version, err
		}
		*item.dest = fmt.Sprintf("%x", hash.Sum(nil))
	}
	return version, nil
}

func installedTag(game string) string {
	data, err := os.ReadFile(filepath.Join(game, modDir, versionName))
	var recorded installedVersion
	if err != nil || json.Unmarshal(data, &recorded) != nil {
		return ""
	}
	actual, err := modHashes(game)
	if err == nil && actual.Launcher == recorded.Launcher && actual.DLL == recorded.DLL {
		return recorded.Tag
	}
	return ""
}

type asset struct {
	Name   string
	URL    string `json:"browser_download_url"`
	Digest string
}
type release struct {
	Tag    string `json:"tag_name"`
	Title  string `json:"name"`
	Assets []asset
}

func latest() (release, error) {
	var rel release
	resp, err := client.Get(releaseAPI)
	if err != nil {
		return rel, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return rel, fmt.Errorf("GitHub returned %s", resp.Status)
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel)
	if err == nil && (rel.Tag == "" || rel.archive().URL == "") {
		err = fmt.Errorf("release has no supported ZIP asset")
	}
	return rel, err
}

func (r release) archive() asset {
	for _, item := range r.Assets {
		if strings.HasSuffix(strings.ToLower(item.Name), ".zip") &&
			strings.HasPrefix(item.URL, "https://github.com/yuiamoroll/EldenRingSeamlessCoopRelease/releases/download/") {
			return item
		}
	}
	return asset{}
}

func atomicWrite(name string, data []byte, mode os.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(name), ".seamless-write-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err = temp.Chmod(mode); err == nil {
		_, err = temp.Write(data)
	}
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), name)
}

func download(item asset, target string) error {
	resp, err := client.Get(item.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %s", resp.Status)
	}
	file, err := os.Create(target)
	if err != nil {
		return err
	}
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, maxArchive+1))
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if size > maxArchive {
		return fmt.Errorf("download exceeds size limit")
	}
	if item.Digest != "" && !strings.EqualFold(item.Digest, fmt.Sprintf("sha256:%x", hash.Sum(nil))) {
		return fmt.Errorf("download checksum mismatch")
	}
	return nil
}

func extract(archive, stage string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	var total uint64
	for _, file := range reader.File {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" || path.Clean(name) != name || strings.ContainsAny(name, `\:`) ||
			(name != launcherName && name != modDir && !strings.HasPrefix(name, modDir+"/")) {
			return fmt.Errorf("unexpected archive path %q", file.Name)
		}
		for _, part := range strings.Split(name, "/") {
			if strings.TrimRight(part, ". ") != part {
				return fmt.Errorf("unsupported archive path %q", name)
			}
		}
		out := filepath.Join(stage, filepath.FromSlash(name))
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(out, 0700); err != nil {
				return err
			}
			continue
		}
		if !file.Mode().IsRegular() || file.UncompressedSize64 > maxArchive-total {
			return fmt.Errorf("unsupported archive entry %q", name)
		}
		total += file.UncompressedSize64
		if err := os.MkdirAll(filepath.Dir(out), 0700); err != nil {
			return err
		}
		if err := extractFile(file, out); err != nil {
			return err
		}
	}
	if !complete(stage) {
		return fmt.Errorf("archive is missing required Seamless Co-op files")
	}
	return nil
}

func extractFile(source *zip.File, target string) error {
	in, err := source.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func install(game string, rel release) (string, error) {
	stage, err := os.MkdirTemp(game, ".seamless-stage-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	archive := filepath.Join(stage, "release.zip")
	if err := download(rel.archive(), archive); err != nil {
		return "", err
	}
	if err := extract(archive, stage); err != nil {
		return "", err
	}

	oldSettings := filepath.Join(game, modDir, settingsName)
	newSettings := filepath.Join(stage, modDir, settingsName)
	if old, err := os.ReadFile(oldSettings); err == nil {
		fresh, err := os.ReadFile(newSettings)
		if err != nil {
			return "", err
		}
		values := map[string]string{}
		for _, option := range parseINI(string(old)) {
			values[option.ID] = option.Value
		}
		if err := atomicWrite(newSettings, []byte(editINI(string(fresh), values)), 0600); err != nil {
			return "", err
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if err := saveCoopPassword(newSettings, ""); err != nil {
		return "", err
	}

	version, err := modHashes(stage)
	if err != nil {
		return "", err
	}
	version.Tag = rel.Tag
	record, err := json.Marshal(version)
	if err != nil {
		return "", err
	}
	if err := atomicWrite(filepath.Join(stage, modDir, versionName), record, 0600); err != nil {
		return "", err
	}

	backup, err := os.MkdirTemp(game, ".seamless-backup-*")
	if err != nil {
		return "", err
	}
	var backedUp, placed []string
	rollback := func(cause error) (string, error) {
		for _, name := range placed {
			if err := os.Rename(filepath.Join(game, name), filepath.Join(stage, name)); err != nil {
				return "", fmt.Errorf("%v; rollback could not remove %s: %v; backup at %s", cause, name, err, backup)
			}
		}
		for _, name := range backedUp {
			if err := os.Rename(filepath.Join(backup, name), filepath.Join(game, name)); err != nil {
				return "", fmt.Errorf("%v; restore %s from %s: %v", cause, name, backup, err)
			}
		}
		os.Remove(backup)
		return "", cause
	}
	for _, name := range []string{launcherName, modDir, "launch_elden_ring_seamlesscoop.exe"} {
		source := filepath.Join(game, name)
		if _, err := os.Lstat(source); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return rollback(err)
		}
		if err := os.Rename(source, filepath.Join(backup, name)); err != nil {
			return rollback(err)
		}
		backedUp = append(backedUp, name)
	}
	for _, name := range []string{launcherName, modDir} {
		if err := os.Rename(filepath.Join(stage, name), filepath.Join(game, name)); err != nil {
			return rollback(err)
		}
		placed = append(placed, name)
	}
	if len(backedUp) == 0 {
		os.Remove(backup)
		return "Installed " + rel.Tag + ".", nil
	}
	return "Installed " + rel.Tag + ". Previous files backed up to " + backup, nil
}
