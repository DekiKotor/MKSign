#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$root"
cargo build --workspace --locked --release
output="$root/dist/linux"
app="$output/MKSign.AppDir"
install -d "$app/usr/bin" "$app/usr/share/doc/mksign"
for name in mksign mksign-gui mksign-broker mksign-pkcs11-worker; do
  install -m 0755 "target/release/$name" "$app/usr/bin/$name"
done
install -m 0755 packaging/linux/AppRun "$app/AppRun"
install -m 0644 packaging/linux/mksign.desktop "$app/mksign.desktop"
install -m 0644 packaging/linux/mksign.xpm "$app/mksign.xpm"
install -m 0644 README.md docs/THIRD-PARTY.md "$app/usr/share/doc/mksign/"
install -m 0644 crates/mksign-gui/ui/fonts/NOTICE.txt "$app/usr/share/doc/mksign/Noto-Sans-NOTICE.txt"
tar -C "$output" -czf "$output/MKSign-preview-linux-x86_64.tar.gz" MKSign.AppDir

if [ -n "${MKSIGN_APPIMAGETOOL:-}" ]; then
  : "${MKSIGN_APPIMAGETOOL_SHA256:?pin the SHA-256 of the packaging tool}"
  actual=$(sha256sum "$MKSIGN_APPIMAGETOOL" | cut -d' ' -f1)
  [ "$actual" = "$MKSIGN_APPIMAGETOOL_SHA256" ]
  : "${MKSIGN_APPIMAGE_RUNTIME:?provide the pinned x86-64 type-2 runtime}"
  : "${MKSIGN_APPIMAGE_RUNTIME_SHA256:?pin the SHA-256 of the type-2 runtime}"
  actual=$(sha256sum "$MKSIGN_APPIMAGE_RUNTIME" | cut -d' ' -f1)
  [ "$actual" = "$MKSIGN_APPIMAGE_RUNTIME_SHA256" ]
  ARCH=x86_64 "$MKSIGN_APPIMAGETOOL" --no-appstream --runtime-file "$MKSIGN_APPIMAGE_RUNTIME" \
    "$app" "$output/MKSign-preview-x86_64.AppImage"
fi
