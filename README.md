<p align="center"><img src="web/logo.png" width="100" alt="ER Seamless Manager logo"></p>

# ER Seamless Manager

Set up **Elden Ring Seamless Co-op** with your friends. The manager finds your Steam installation, downloads the mod, and walks you through the password and Steam shortcut. It opens in its own desktop window.

**[Download ER Seamless Manager 1.0.1](https://github.com/ZeroCLS/ER-Seamless-Manager/releases/tag/1.0.1)**

**Steam Deck TL;DR** · Switch to Desktop Mode, open **Konsole**, and paste this line to download and install the manager.

```sh
curl -fL -o "$HOME/Downloads/ER-Seamless-Manager-x86_64.flatpak" "https://github.com/ZeroCLS/ER-Seamless-Manager/releases/download/1.0.1/ER-Seamless-Manager-x86_64.flatpak" && flatpak install --user --or-update "$HOME/Downloads/ER-Seamless-Manager-x86_64.flatpak"
```

## 1. Install the manager

### Steam Deck and SteamOS

1. On Steam Deck, press the **Steam** button and choose **Power → Switch to Desktop**.
2. Download [ER-Seamless-Manager-x86_64.flatpak](https://github.com/ZeroCLS/ER-Seamless-Manager/releases/download/1.0.1/ER-Seamless-Manager-x86_64.flatpak) to your **Downloads** folder.
3. Open the desktop application menu in the bottom-left corner and search for **Konsole**. Open it, paste this command, and press **Enter**.

   ```sh
   flatpak install --user --or-update "$HOME/Downloads/ER-Seamless-Manager-x86_64.flatpak"
   ```

   If Flatpak asks to add **Flathub** or install the **GNOME runtime**, accept. The first install may take a few minutes while the runtime downloads.
4. Open **ER Seamless Manager** from the desktop application menu. Stay in Desktop Mode while setting up the mod and its Steam shortcut below.

To update the manager, download the new Flatpak and run the install command again with the new file in Downloads.

### Other Linux PCs (x86-64)

1. Download **ER-Seamless-Manager-linux-x86_64.AppImage** from the release.
2. Right-click the downloaded file and open **Properties → Permissions**. Enable **Allow executing file as program**. If your file manager uses different wording, run the first command below from your Downloads folder.
3. Double-click the AppImage. On Ubuntu 24.04 and newer, install WebKitGTK 4.1 if the window doesn't open. The AppImage uses your system’s WebKitGTK runtime.

   ```sh
   chmod +x ER-Seamless-Manager-linux-x86_64.AppImage
   sudo apt install libwebkit2gtk-4.1-0
   ./ER-Seamless-Manager-linux-x86_64.AppImage
   ```

   If you see a FUSE error, run `./ER-Seamless-Manager-linux-x86_64.AppImage --appimage-extract-and-run` from the same folder. On other distributions, look for WebKitGTK **4.1** in your package manager.

### Windows x86-64 · untested

1. Download **ER-Seamless-Manager-windows-x86_64.msi**. Double-click it and follow the installer, then open **ER Seamless Manager** from Start. For a portable copy, download the matching **.exe** and open it directly.
2. If Windows asks for WebView2, install the **Evergreen Runtime** from [Microsoft](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section) and reopen the app.

**Windows testing and SmartScreen.** The Windows installer and portable executable were built but have yet to be run on Windows. Both files are unsigned because code signing is outside the maintainer’s budget. SmartScreen may show an unknown-publisher or unrecognized-app warning for the download. That warning can reflect signing or reputation. Verify the download came from this repository and use the release checksums if you want to confirm the file matches. [Microsoft SmartScreen documentation](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)

## 2. Install and configure Seamless Co-op

1. Install **Elden Ring** in Steam. Quit Elden Ring and the co-op launcher before installing the mod, updating it, or copying characters.
2. Open **ER Seamless Manager → Setup**. When a game folder is listed, the manager has already found it. Otherwise, click **Browse** and choose the Elden Ring folder. In Steam you can find it under **Elden Ring → Manage → Browse local files**.
3. Click **Check for updates**, then **Install mod** and confirm. If the mod is installed already, review the release details on the mod author’s GitHub page before choosing **Install release**. Use the same mod version as your friends. [Seamless Co-op releases](https://github.com/yuiamoroll/EldenRingSeamlessCoopRelease/releases)
4. Open **Mod settings**. Enter a **Co-op password** shared by everyone in your group and click **Save settings**.

## 3. Launch the mod through Steam

1. In the Steam window, choose **Steam → Exit**. If the window is already closed, right-click the Steam icon near the clock and choose **Exit**.
2. In the manager, open **Steam shortcut**, choose your Steam account, and click **Add non-Steam game**.
3. Reopen Steam. Find **Elden Ring Seamless Co-op** in your library.
4. **Linux only:** open the shortcut’s **Properties → Compatibility**. Enable **Force the use of a specific Steam Play compatibility tool** and select Proton.
5. Click **Play** on the **Elden Ring Seamless Co-op** shortcut. For help starting a session, see the mod’s own guide. [Seamless Co-op install and play guide](https://ersc-docs.github.io/how-to-install-and-update/)

On Steam Deck, you can now open **Return to Gaming Mode** on the desktop. Find the shortcut under **Library → Non-Steam**.

## Optional: Copy your existing characters

1. **Linux only:** Launch Seamless Co-op to its main menu once with the same Steam account you use for vanilla Elden Ring. Quit the game.
2. Open **Save files** in the manager and click **Rescan saves**.
3. Review the source and destination, click **Copy to Seamless Co-op**, and confirm. The manager copies your vanilla save and backs up any co-op save it replaces. [Seamless Co-op save FAQ](https://ersc-docs.github.io/faq/#general-use)

## Updating the mod later

Quit Elden Ring and use **Setup → Check for updates → Install release**. The installer preserves matching settings and keeps a backup of the previous mod files in the game folder. An installation performed outside the manager may show its version as **Unknown**.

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
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64 --icon web/logo.png --manifest gui --product-name 'ER Seamless Manager' --product-version 1.0.0 --file-version 1.0.0
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags production -ldflags=-H=windowsgui -o dist/ER-Seamless-Manager-windows-x86_64.exe .
python3 -c "from PIL import Image; Image.open('web/logo.png').save('dist/er-seamless-manager.ico')"
wixl -a x64 -o dist/ER-Seamless-Manager-windows-x86_64.msi packaging/windows.wxs
```

This is an independent manager for the Seamless Co-op mod. Elden Ring and the mod are separate downloads.
