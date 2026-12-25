package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fixtureSave(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkSave(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("save %s = %q, %v; want %q", path, data, err, want)
	}
}

func TestLinuxSaveCopyAcrossPrefixes(t *testing.T) {
	root := t.TempDir()
	save := func(prefix, account, name string) string {
		return filepath.Join(root, prefix, "pfx", "drive_c", "users", "steamuser", "AppData", "Roaming", "EldenRing", account, name)
	}
	source := fixtureSave(t, save(appID, "76561198000000001", vanillaSave), "vanilla")
	target := fixtureSave(t, save("3000000000", "76561198000000001", "ER0000.custom"), "co-op")
	other := fixtureSave(t, save("3000000000", "76561198000000002", "ER0000.custom"), "another account")
	copies, found := linuxSaveCopies([]string{root}, "ER0000.custom")
	if !found || len(copies) != 1 || copies[0] != (saveCopy{source, target, true}) {
		t.Fatalf("unexpected save pairs: %v", copies)
	}

	if _, err := copySave(copies[0], false); err == nil {
		t.Fatal("replacement proceeded without approval")
	}
	checkSave(t, target, "co-op")
	backup, err := copySave(copies[0], true)
	if err != nil {
		t.Fatal(err)
	}
	checkSave(t, backup, "co-op")
	checkSave(t, target, "vanilla")
	checkSave(t, source, "vanilla")
	checkSave(t, other, "another account")
}

func TestWindowsSaveCopyInPlace(t *testing.T) {
	appData := t.TempDir()
	account := filepath.Join(appData, "EldenRing", "76561198000000001")
	source := fixtureSave(t, filepath.Join(account, vanillaSave), "vanilla")
	target := filepath.Join(account, "ER0000.co2")
	copies := windowsSaveCopies(appData, "ER0000.co2")
	if len(copies) != 1 || copies[0] != (saveCopy{source, target, false}) {
		t.Fatalf("unexpected save pairs: %v", copies)
	}
	if backup, err := copySave(copies[0], false); err != nil || backup != "" {
		t.Fatalf("copy: %s, %v", backup, err)
	}
	checkSave(t, target, "vanilla")
	checkSave(t, source, "vanilla")
}

func TestSaveExtensionProtectsVanilla(t *testing.T) {
	for _, value := range []string{"SL2", "../co2", ""} {
		if _, err := coOpSaveName([]option{{ID: "save.save_file_extension", Value: value}}); err == nil {
			t.Errorf("accepted save extension %q", value)
		}
	}
}
