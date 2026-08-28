#!/usr/bin/env bash
# .github/scripts/package-linux.sh
#
# Packages the fyne-cross linux build output as a .deb and an .AppImage.
# Run from the repo root, AFTER `fyne-cross linux -arch=<arch> ...` has
# produced:
#   fyne-cross/dist/linux-<arch>/noduspad-pc-gui.tar.xz
#   fyne-cross/bin/linux-<arch>/gui
#
# Usage: package-linux.sh <arch: amd64|arm64> <version>
#
# Verified locally (2026-08-28) end-to-end for amd64 on a real x86_64
# Linux host using dockerd (rootful) + dpkg-deb + linuxdeploy/appimagetool.
# arm64 was verified only up to the fyne-cross binary (a real aarch64 ELF
# was produced) — the dpkg-deb/linuxdeploy/appimagetool steps for arm64
# were NOT executed locally (no aarch64 execution capability on this
# sandbox host, no qemu binfmt registered). They are expected to work
# unchanged when this script runs on a native arm64 GitHub Actions runner
# (ubuntu-24.04-arm), since dpkg-deb and linuxdeploy/appimagetool are
# architecture-agnostic shell/Go tooling driven by this same script —
# but that combination itself is unverified.
set -euo pipefail

ARCH="${1:?usage: package-linux.sh <amd64|arm64> <version>}"
VERSION="${2:?usage: package-linux.sh <amd64|arm64> <version>}"

APP_ID="com.noduspadpc.gui"
APP_NAME="noduspad-pc-gui"
ICON_SRC="cmd/gui/icon.png"

case "$ARCH" in
  amd64) APPIMAGE_ARCH=x86_64 ;;
  arm64) APPIMAGE_ARCH=aarch64 ;;
  *) echo "unsupported arch: $ARCH (expected amd64 or arm64)" >&2; exit 1 ;;
esac

TAR="fyne-cross/dist/linux-${ARCH}/${APP_NAME}.tar.xz"
BIN="fyne-cross/bin/linux-${ARCH}/gui"
OUT_DIR="dist-packages"
mkdir -p "$OUT_DIR"

for f in "$TAR" "$BIN" "$ICON_SRC"; do
  [ -f "$f" ] || { echo "expected input not found: $f" >&2; exit 1; }
done

# ---------------------------------------------------------------------
# .deb
#
# fyne-cross's tar.xz already ships the exact FHS layout dpkg-deb wants
# (usr/local/bin, usr/local/share/applications, usr/local/share/pixmaps)
# plus a `make install` Makefile we don't need for a .deb — extract it,
# drop the Makefile, add a DEBIAN/control file, and build.
# ---------------------------------------------------------------------
DEBROOT="$(mktemp -d)/pkgroot"
mkdir -p "$DEBROOT/DEBIAN"
tar -xJf "$TAR" -C "$DEBROOT"
rm -f "$DEBROOT/Makefile"

cat > "$DEBROOT/DEBIAN/control" <<EOF
Package: ${APP_NAME}
Version: ${VERSION}
Section: utils
Priority: optional
Architecture: ${ARCH}
Maintainer: Jesus Uzcategui <uzcateguijesusdev@gmail.com>
Description: NativeStreamDeck / noduspad-pc GUI
 Remote control server GUI for NativeStreamDeck, built with Fyne.
EOF

dpkg-deb --build --root-owner-group "$DEBROOT" "$OUT_DIR/${APP_NAME}_${VERSION}_${ARCH}.deb"

# ---------------------------------------------------------------------
# .AppImage
#
# Needs linuxdeploy (bundles the binary + libs into an AppDir, following
# the freedesktop AppDir spec) and appimagetool (squashfs's the AppDir
# into the final self-mounting AppImage). Both ship only as standalone
# AppImages themselves, so we run them with --appimage-extract-and-run
# — CI containers don't have FUSE, and that flag makes both tools
# extract-and-exec instead of trying to mount via FUSE.
#
# GOTCHA (found while verifying this script): linuxdeploy hard-rejects
# non-square icons ("Icon has invalid x resolution"). cmd/gui/icon.png
# is 572x489, so it must be padded to a square and resized to a valid
# icon-theme size (256x256) before handing it to linuxdeploy.
#
# GOTCHA 2: the Exec= line in the .desktop file and the -i icon file's
# basename must match the name of the binary/icon linuxdeploy deploys
# into the AppDir, or linuxdeploy fails with "Could not find suitable
# icon" / a broken Exec. fyne-cross always names its linux binary "gui"
# (from the cmd/gui package dir, ignoring -name), so we copy it to
# APP_NAME first and point Exec=/Icon=/the -e/-i flags at that name.
# ---------------------------------------------------------------------
command -v convert >/dev/null 2>&1 || {
  sudo apt-get update -qq
  sudo apt-get install -y -qq imagemagick
}

# linuxdeploy needs to `ldd`-resolve the binary's shared library deps to
# decide what to bundle vs. skip (it blacklists core libs like libGL/libX11
# that are assumed present on any target desktop, but it still needs them
# installed HERE to inspect and blacklist them — on a minimal/headless
# runner image without them, dependency resolution errors out with
# "Could not find dependency: libwayland-client.so.0" instead of skipping
# it). Install the standard Fyne/GLFW runtime lib set if missing.
dpkg -s libwayland-client0 >/dev/null 2>&1 || {
  sudo apt-get update -qq
  sudo apt-get install -y -qq \
    libgl1 libx11-6 libxcursor1 libxrandr2 libxinerama1 libxi6 libxxf86vm1 \
    libwayland-client0 libwayland-cursor0 libwayland-egl1 libxkbcommon0 libegl1
}

WORKDIR="$(mktemp -d)"
SQICON="${WORKDIR}/${APP_NAME}.png"
convert "$ICON_SRC" -background none -gravity center -extent 572x572 -resize 256x256 "$SQICON"

NAMED_BIN="${WORKDIR}/${APP_NAME}"
cp "$BIN" "$NAMED_BIN"
chmod +x "$NAMED_BIN"

DESKTOP="${WORKDIR}/${APP_NAME}.desktop"
cat > "$DESKTOP" <<EOF
[Desktop Entry]
Type=Application
Name=noduspad-pc
Comment=Servidor de control remoto para NativeStreamDeck
Exec=${APP_NAME}
Icon=${APP_NAME}
StartupWMClass=${APP_ID}
Categories=Utility;
Terminal=false
EOF

curl -sL -o "${WORKDIR}/linuxdeploy.AppImage" \
  "https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-${APPIMAGE_ARCH}.AppImage"
curl -sL -o "${WORKDIR}/appimagetool.AppImage" \
  "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-${APPIMAGE_ARCH}.AppImage"
chmod +x "${WORKDIR}/linuxdeploy.AppImage" "${WORKDIR}/appimagetool.AppImage"

APPDIR="${WORKDIR}/AppDir"
rm -rf "$APPDIR"
ARCH="$APPIMAGE_ARCH" "${WORKDIR}/linuxdeploy.AppImage" --appimage-extract-and-run \
  --appdir "$APPDIR" -e "$NAMED_BIN" -i "$SQICON" -d "$DESKTOP"

ARCH="$APPIMAGE_ARCH" "${WORKDIR}/appimagetool.AppImage" --appimage-extract-and-run \
  "$APPDIR" "${OUT_DIR}/${APP_NAME}-${APPIMAGE_ARCH}.AppImage"

echo "Packaged:"
ls -la "$OUT_DIR"
