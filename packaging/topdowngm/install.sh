#!/bin/sh
# Installs C64 TopDown GM for the current user (no root needed).
set -e
cd "$(dirname "$0")"
mkdir -p "$HOME/.local/bin" "$HOME/.local/share/applications" "$HOME/.local/share/icons/hicolor/256x256/apps"
install -m 755 c64topdowngm "$HOME/.local/bin/c64topdowngm"
install -m 644 c64topdowngm.png "$HOME/.local/share/icons/hicolor/256x256/apps/c64topdowngm.png"
sed "s|^Exec=c64topdowngm|Exec=$HOME/.local/bin/c64topdowngm|" c64topdowngm.desktop > "$HOME/.local/share/applications/c64topdowngm.desktop"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$HOME/.local/share/applications" || true
echo "C64 TopDown GM installed. Start it from your application menu or with: ~/.local/bin/c64topdowngm"
