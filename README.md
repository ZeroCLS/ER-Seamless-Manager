<p align="center"><img src="web/logo.png" width="100" alt="ER Seamless Manager logo"></p>

# ER Seamless Manager

Set up **Elden Ring Seamless Co-op** with your friends. The manager finds your Steam installation, downloads the mod, and walks you through the password and Steam shortcut. It opens in its own desktop window.

**[Download ER Seamless Manager 1.1.1](https://github.com/ZeroCLS/ER-Seamless-Manager/releases/tag/1.1.1)**

**Steam Deck quick install** · Switch to Desktop Mode, open **Konsole**, and paste this line to download and install the manager.

```sh
curl -fL -o "$HOME/Downloads/ER-Seamless-Manager-x86_64.flatpak" "https://github.com/ZeroCLS/ER-Seamless-Manager/releases/download/1.1.1/ER-Seamless-Manager-x86_64.flatpak" && flatpak install --user --or-update "$HOME/Downloads/ER-Seamless-Manager-x86_64.flatpak"
```

## 1. Install the manager

### Steam Deck and other Linux PCs (x86-64)

**Use the Flatpak.** It uses a shared runtime that Flatpak can install for you.

1. **On Steam Deck, switch to Desktop Mode.** Press the **Steam** button and choose **Power → Switch to Desktop**. On other Linux PCs, start with step 2.

   *This gives you access to the desktop apps you’ll use to install the manager.*
2. Download [ER-Seamless-Manager-x86_64.flatpak](https://github.com/ZeroCLS/ER-Seamless-Manager/releases/download/1.1.1/ER-Seamless-Manager-x86_64.flatpak) to your **Downloads** folder.
3. **Open Konsole on Steam Deck, or Terminal on another Linux PC.** Paste this command and press **Enter**. If your PC says `flatpak` is missing, install **Flatpak** with your distribution’s package manager, then try again.

   ```sh
   flatpak install --user --or-update "$HOME/Downloads/ER-Seamless-Manager-x86_64.flatpak"
   ```

   *This installs the manager from your Downloads folder. If you’re asked to add Flathub or install the GNOME runtime, accept so the manager gets the files it needs to open.*
4. Open **ER Seamless Manager** from the desktop application menu. On Steam Deck, stay in Desktop Mode while setting up the mod and its Steam shortcut below.

To update the manager, download the new Flatpak and run the install command again with the new file in Downloads.

### Windows x86-64

1. Download **ER-Seamless-Manager-windows-x86_64.msi**. Double-click it and follow the installer, then open **ER Seamless Manager** from Start. For a portable copy, download the matching **.exe** and open it directly.
2. If Windows asks for WebView2, install the **Evergreen Runtime** from [Microsoft](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section) and reopen the app.

**Windows testing.** A previous release was verified to open on Windows. The 1.1.1 Windows packages were built on Linux.

**SmartScreen.** The installer and portable executable are unsigned because code signing is outside the maintainer’s budget. SmartScreen may show an unknown-publisher or unrecognized-app warning for the download. That warning can reflect signing or reputation. Verify the download came from this repository and use the release checksums if you want to confirm the file matches. [Microsoft SmartScreen documentation](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)

## 2. Install Seamless Co-op and set your group password

1. **Install Elden Ring in Steam and close the game if it’s running.**

   *Closing the game lets the manager install the mod while the game files are free to use.*

2. **Open ER Seamless Manager and select Setup.** If **Find Elden Ring** appears, click **Browse…**, choose your Elden Ring folder, and click **Use folder**.

   *This tells the manager where to put the mod. To find the folder, open Elden Ring in Steam and choose **Manage → Browse local files**.*

3. **Click Find the latest version, then Install mod.** Click **Install** to confirm.

   *The manager checks for the latest release from the mod author and downloads it for you. Everyone in your group should use the same mod version.* [Seamless Co-op releases](https://github.com/yuiamoroll/EldenRingSeamlessCoopRelease/releases)

   ![Setup with Elden Ring already detected and the Find the latest version button visible](docs/screenshots/setup.png)

4. **Under Set your co-op password, enter the password your group uses.** The manager saves it when you click **Launch game**. If you leave the field empty, the manager keeps your saved password or uses `1234` if none is set. You can also change the password in **Mod settings**.

   ![Mod settings screen showing the co-op password field and Save settings button](docs/screenshots/mod-settings.png)

5. **To bring over existing characters, click Copy vanilla characters.** See [Copy vanilla characters](#optional-bring-your-existing-characters-into-co-op) for the save-copy steps. You can skip this and go straight to **Launch game**.

6. **Click Launch game.** On Steam Deck and Linux, complete the Steam shortcut setup below before launching from the manager.

   ![Setup after installation showing the co-op password field, optional character copy, and Launch game button](docs/screenshots/setup-installed.png)

## 3. Add Seamless Co-op to Steam and play

1. **In Steam, choose Steam → Exit.** If you’ve already closed the window, right-click the Steam icon near the clock and choose **Exit**.

   *Steam needs to be fully closed so the manager can save the shortcut to your library.*

2. **In the manager, open Steam shortcut.** Choose your account under **Steam account** and click **Add non-Steam game**. If asked, confirm only after Steam has fully closed.

   *This gives Seamless Co-op its own Play button in your Steam library.*

   **Steam shortcut screenshot.** When your Steam account is selected, click **Add non-Steam game**.

   ![Steam shortcut screen showing an example Steam account and the Add non-Steam game button](docs/screenshots/steam-shortcut.png)

3. **Reopen Steam and find Elden Ring Seamless Co-op in your library.** On **Steam Deck and Linux**, open the shortcut’s **Properties → Compatibility**, turn on **Force the use of a specific Steam Play compatibility tool**, and choose Proton. On **Windows**, go straight to the next step.

   *Proton lets the Windows mod launcher run on Steam Deck and Linux.*

4. **Return to Setup in the manager and click Launch game.** You can also click **Play** on Elden Ring Seamless Co-op in Steam. To play with a character you already have, follow the optional steps below first.

   *On Steam Deck, you can use **Return to Gaming Mode** and find the shortcut under **Library → Non-Steam**.* [Seamless Co-op play guide](https://ersc-docs.github.io/how-to-install-and-update/)

## Optional: Bring your existing characters into co-op

1. **Close Elden Ring and open Save files in the manager.**

   *The manager needs the game closed so it can safely write the copy.*

2. **Click Copy to Seamless Co-op, then Copy save.** If you see more than one save, choose the one you want and check **Copy from** and **Copy to** before confirming.

   *The manager makes a separate copy of your regular Elden Ring save for co-op. If you have co-op progress already, the manager backs it up before replacing the co-op save.*

   **Save files screenshot.** This shows what you’ll see when the manager has found both saves and is ready to copy your characters.

   ![Save files screen showing the save paths and Copy to Seamless Co-op button](docs/screenshots/save-files.png)

3. **Open Elden Ring Seamless Co-op from Steam and load your character.**

<details>
<summary>What if the copy button is greyed out?</summary>

- **Steam Deck and Linux:** If the manager asks you to launch Seamless Co-op, start it from the Steam shortcut with the same account you used for regular Elden Ring. Reach the main menu, quit the game, then click **Rescan saves** in **Save files**. The first launch gives the manager a co-op save to use as a guide for where to put your copy.
- **Windows:** You can copy before your first co-op launch. The manager puts the co-op copy next to your regular save.
- **If the manager can’t find your regular save:** Open Elden Ring from its usual Steam entry, create a character, and quit. Back in **Save files**, click **Rescan saves** to pick up the new save.

[Seamless Co-op save FAQ](https://ersc-docs.github.io/faq/#general-use)

</details>

*Screenshots show the desktop Linux app with example Steam paths and saves.*

## Updating the mod later

1. **Close Elden Ring, open Setup, and click Find the latest version.**
2. **If a newer version is available, click Install release, then Install.**

   *The manager keeps a backup of the previous mod files and carries over settings that the new version still uses. If you installed the mod yourself, the manager may show the installed version as **Unknown**.*

## Build from source

The desktop window uses Wails. The HTML, CSS, JavaScript, and logo are embedded in the Go executable. Use Go 1.26 or newer.

### Linux

```sh
sudo apt install build-essential pkg-config libwebkit2gtk-4.1-dev
mkdir -p dist
go test -tags webkit2_41 ./...
CGO_ENABLED=1 go build -trimpath -tags 'production webkit2_41' -o dist/ER-Seamless-Manager-linux-x86_64 .
# With appimagetool on PATH, or APPIMAGETOOL set to its path
packaging/build-appimage.sh
```

To package the Linux executable for SteamOS, install the GNOME 50 SDK from Flathub and build the bundle.

```sh
flatpak install --user flathub org.gnome.Sdk//50
packaging/build-flatpak.sh
```

### Windows

The Windows build can be cross-compiled with CGO disabled. Generate the executable’s icon resource from the project logo first.

```sh
mkdir -p dist
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon web/logo.png --manifest gui --product-name 'ER Seamless Manager' --product-version 1.1.1 --file-version 1.1.1
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags production -ldflags=-H=windowsgui -o dist/ER-Seamless-Manager-windows-x86_64.exe .
python3 -c "from PIL import Image; Image.open('web/logo.png').save('dist/er-seamless-manager.ico')"
wixl -a x64 -o dist/ER-Seamless-Manager-windows-x86_64.msi packaging/windows.wxs
```

This is an independent manager for the Seamless Co-op mod. Elden Ring and the mod are separate downloads.
