# ER Seamless Manager

ER Seamless Manager is a Go and Wails desktop app for installing and updating the Elden Ring Seamless Co-op mod. It detects Steam libraries, edits co-op settings, copies vanilla characters with a backup, and creates a non-Steam shortcut for the mod launcher. Its audience includes first-time players on Steam Deck, Linux, and Windows. The [README](README.md) is the player guide and links to the release downloads.

## Source map

| File | Responsibility |
| --- | --- |
| `main.go` | Wails window, embedded frontend, and the `Desktop` methods exposed to JavaScript |
| `web/app.js`, `web/index.html`, `web/style.css` | Setup, mod settings, save files, and Steam shortcut screens |
| `manager.go` | UI state and action dispatch |
| `steam.go` | Steam roots and libraries, game discovery, and `shortcuts.vdf` |
| `mod.go`, `ini.go` | Release downloads, mod installation, and settings |
| `saves.go`, `saves_test.go` | Windows and Proton save discovery, copying, and backups |
| `packaging/` | SteamOS Flatpak, Linux AppImage, and Windows MSI packaging |

The frontend is embedded directly in the Go executable and has no separate build step. Follow changes to action names or state fields through both `manager.go` and `web/app.js`.

## Build and verify

Use Go 1.26 or newer. On Linux, install the GTK/WebKitGTK 4.1 development packages listed in the [build instructions](README.md#build-from-source), then run:

```sh
go test -tags 'production webkit2_41' ./...
mkdir -p dist
CGO_ENABLED=1 go build -trimpath -tags 'production webkit2_41' -o dist/ER-Seamless-Manager-linux-x86_64 .
```

For SteamOS packaging changes, build with `packaging/build-flatpak.sh` and install the resulting bundle through the README command. Check launch, Steam library detection, mod settings, save copies, and shortcut creation. Include a microSD library when Steam Deck hardware is available. Use temporary Steam and save fixtures for tests that write data.

## Release and player documentation

- Follow the existing numeric tag format, such as `1.0.1`. Keep README release links and asset names consistent with the published downloads.
- Generate `SHA256SUMS.txt` from the exact files attached to the release. Keep downloads and temporary build files under `dist/`.
- List what you tested on desktop Linux, Steam Deck, and Windows separately. The SteamOS Flatpak uses the GNOME runtime for WebKitGTK 4.1. The AppImage uses the host WebKitGTK runtime.
- Write player instructions in click order using the labels visible on screen. Put Steam Deck instructions first in the install guide.
