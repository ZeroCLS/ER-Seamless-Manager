#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
binary=dist/ER-Seamless-Manager-linux-x86_64
image=dist/ER-Seamless-Manager-linux-x86_64.AppImage
: "${APPIMAGETOOL:=appimagetool}"
stage=$(mktemp -d)
trap 'rm -r -- "$stage"' EXIT
appdir=$stage/AppDir
install -Dm755 "$binary" "$appdir/usr/bin/er-seamless-manager"
install -Dm644 web/logo.png "$appdir/usr/share/icons/hicolor/256x256/apps/er-seamless-manager.png"
install -Dm644 packaging/er-seamless-manager.desktop "$appdir/usr/share/applications/er-seamless-manager.desktop"
ln -s usr/share/applications/er-seamless-manager.desktop "$appdir/er-seamless-manager.desktop"
ln -s usr/share/icons/hicolor/256x256/apps/er-seamless-manager.png "$appdir/er-seamless-manager.png"
ln -s er-seamless-manager.png "$appdir/.DirIcon"

cat > "$appdir/AppRun" <<'LAUNCHER'
#!/bin/sh
set -eu
appdir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
exec "$appdir/usr/bin/er-seamless-manager" "$@"
LAUNCHER
chmod 755 "$appdir/AppRun"
ARCH=x86_64 "$APPIMAGETOOL" "$appdir" "$image"
