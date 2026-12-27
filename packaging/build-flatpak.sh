#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
app_id=io.github.ZeroCLS.ERSeamlessManager
runtime_version=50
binary=dist/ER-Seamless-Manager-linux-x86_64
bundle=dist/ER-Seamless-Manager-x86_64.flatpak
stage=$(mktemp -d)
trap 'rm -r -- "$stage"' EXIT
build=$stage/build

flatpak build-init --arch=x86_64 "$build" "$app_id" org.gnome.Sdk org.gnome.Platform "$runtime_version"
install -Dm755 "$binary" "$build/files/bin/er-seamless-manager"
install -Dm644 web/logo.png "$build/files/share/icons/hicolor/256x256/apps/$app_id.png"
install -d "$build/files/share/applications"
sed "s/^Icon=.*/Icon=$app_id/" packaging/er-seamless-manager.desktop > "$build/files/share/applications/$app_id.desktop"

# Steam's legacy paths link into its data directory. External Steam libraries
# on a Deck commonly live below /run/media.
flatpak build-finish --command=er-seamless-manager \
    --share=network --share=ipc --socket=x11 --device=dri \
    --filesystem='~/.steam' --filesystem='~/.local/share/Steam' \
    --filesystem='~/.var/app/com.valvesoftware.Steam/.local/share/Steam' \
    --filesystem=/run/media --filesystem=/media --filesystem=/mnt \
    "$build"
flatpak build-export --arch=x86_64 "$stage/repo" "$build" stable
flatpak build-bundle --arch=x86_64 \
    --runtime-repo=https://dl.flathub.org/repo/flathub.flatpakrepo \
    "$stage/repo" "$bundle" "$app_id" stable
