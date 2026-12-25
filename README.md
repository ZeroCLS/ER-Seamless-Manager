# Seamless Manager

Manage Elden Ring Seamless Co-op on Windows, Linux, and Steam Deck desktop mode. The app is a single Go executable with an embedded interface that opens in your default browser. It listens on a temporary loopback port and keeps running until you close its terminal or press Ctrl+C.

## Use

1. Run the executable. The manager searches Steam libraries for Elden Ring. If it misses your installation, paste the Elden Ring folder or its `Game` directory into **Game location**.
2. Select **Check for updates** to read the upstream GitHub release. Review the release label, then install if desired. The upstream release can be labelled beta.
3. Open **Mod settings** to edit your co-op password and other settings. The editor groups options by INI section and shows the descriptions shipped with the mod.
4. To add the launcher to Steam, fully exit Steam, select an account in the manager, and click **Add non-Steam game**. Restart Steam. On Linux or Steam Deck, open the shortcut’s **Properties → Compatibility** and force a Proton version before launching.

5. To import your vanilla characters, exit Elden Ring and use **Copy vanilla characters**. On Linux, first launch Seamless Co-op to the main menu with the same Steam account, exit, and click **Rescan saves**.

On Windows the app finds the SteamID folder under `%APPDATA%/EldenRing`. On Linux it finds `ER0000.sl2` in Elden Ring’s Proton prefix (Steam app ID `1245620`) and looks for an existing co-op save with the same SteamID across the Steam libraries’ Proton prefixes. The copy uses the mod’s configured save extension, which defaults to `co2`. The manager preserves the original vanilla save. If the co-op destination already exists, it asks for confirmation and backs up that file beside the destination before replacing it. [Seamless Co-op save FAQ](https://ersc-docs.github.io/faq/#general-use)

The manager recognizes an installation by finding `ersc_launcher.exe`, `SeamlessCoop/ersc.dll`, and `SeamlessCoop/ersc_settings.ini` beside `eldenring.exe`. That layout is the same under Proton. Steam’s library configuration and Elden Ring app manifest identify which library contains the game. The shortcut and the Proton prefix are independent of the presence of the mod files. [Seamless Co-op installation guide](https://ersc-docs.github.io/how-to-install-and-update/) · [Valve Proton](https://github.com/ValveSoftware/Proton)

Updates use the ZIP from the mod author’s GitHub release and verify the published digest when available. The installer uses the new INI template and carries over matching section and key values. Previous mod files, including the old INI and any custom files, are retained in a `.seamless-backup-*` directory under `Game`. The installer keeps save files outside its update scope. For installations the manager did not create, the version displays as **Unknown**. [Upstream GitHub releases](https://github.com/yuiamoroll/EldenRingSeamlessCoopRelease/releases)

## Build

Use Go 1.23 or later. The binaries use Go’s standard library and require no CGO. A desktop browser is required for the interface.

```sh
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o dist/seamless-manager-linux-amd64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o dist/seamless-manager-windows-amd64.exe .
```
