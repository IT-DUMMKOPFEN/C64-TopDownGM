#!/bin/sh
# Builds the stand-alone C64 Game Editor (test version) for Windows, macOS and Linux into dist/.
# It is the C64 DPainter program started as the game editor (app.StartTool = game).
set -eu
cd "$(dirname "$0")/.."
DIST=${DIST:-dist}
WORK="$DIST/.gwork"
VNUM=$(sed -n 's/.*GameEditorVersion *= *"\([^"]*\)".*/\1/p' internal/app/*.go | head -n 1)
echo "C64 Game Editor $VNUM"
rm -rf "$WORK"
mkdir -p "$WORK" "$DIST"
export CGO_ENABLED=0
LD="-s -w -X c64dpainter/internal/app.StartTool=game"

echo "- Windows (x86-64)"
mkdir -p "$WORK/win"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui $LD" -o "$WORK/win/C64GameEditor.exe" ./cmd/c64dpainter
(cd "$WORK/win" && zip -qr "../../C64GameEditor-Windows.zip" .)

for arch in x86_64:amd64 arm64:arm64; do
	name=${arch%%:*}
	goarch=${arch##*:}
	echo "- Linux ($name)"
	pkg="$WORK/c64gameeditor-linux-$name"
	mkdir -p "$pkg"
	GOOS=linux GOARCH=$goarch go build -trimpath -ldflags "$LD" -o "$pkg/c64gameeditor" ./cmd/c64dpainter
	chmod 755 "$pkg/c64gameeditor"
	tar -C "$WORK" -czf "$DIST/C64GameEditor-linux-$name.tar.gz" "c64gameeditor-linux-$name"
done

for arch in Silicon:arm64 Intel:amd64; do
	name=${arch%%:*}
	goarch=${arch##*:}
	echo "- macOS ($name)"
	GOOS=darwin GOARCH=$goarch go build -trimpath -ldflags "$LD" -o "$WORK/C64GameEditor_$goarch" ./cmd/c64dpainter
	python3 tools/macbundle.py "$WORK/C64GameEditor_$goarch" res/c64dpainter.png "$WORK/mac-$name" "$VNUM" "C64 Game Editor" C64GameEditor org.c64dpainter.gameeditor >/dev/null
	sed -e "s|C64 DPainter|C64 Game Editor|g" "packaging/macos/How to open.txt" | sed -e "s|{CPU}|$name|" -e "s|{OTHER}||" >"$WORK/mac-$name/How to open.txt"
	(cd "$WORK/mac-$name" && zip -qry "../../C64GameEditor-macOS-$name.zip" .)
done
rm -rf "$WORK"
ls -l "$DIST"/C64GameEditor*
