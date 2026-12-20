#!/bin/sh
# Builds C64 TopDown GM for Windows 11, macOS (Apple silicon) and Linux into dist/.
#   DIST=/tmp/x tools/build-topdowngm.sh          Windows, macOS Silicon, Linux x86-64 + arm64
#   MAC_INTEL=1 tools/build-topdowngm.sh          also macOS Intel
set -eu
cd "$(dirname "$0")/.."
DIST=${DIST:-dist}
WORK="$DIST/.tdwork"
VNUM=$(sed -n 's/^const AppVersion *= *"\([^"]*\)".*/\1/p' internal/app/app.go)
APP="C64 TopDown GM"
echo "$APP $VNUM"
rm -rf "$WORK"
mkdir -p "$WORK" "$DIST"
export CGO_ENABLED=0
LD="-s -w"

echo "- Windows 11 (x86-64)"
mkdir -p "$WORK/win"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui $LD" -o "$WORK/win/C64TopDownGM.exe" ./cmd/c64topdowngm
rm -f "$DIST/C64TopDownGM-Windows.zip"
(cd "$WORK/win" && zip -qr "../../C64TopDownGM-Windows.zip" .)

for arch in x86_64:amd64 arm64:arm64; do
	name=${arch%%:*}
	goarch=${arch##*:}
	echo "- Linux ($name)"
	pkg="$WORK/c64topdowngm-linux-$name"
	mkdir -p "$pkg"
	GOOS=linux GOARCH=$goarch go build -trimpath -ldflags "$LD" -o "$pkg/c64topdowngm" ./cmd/c64topdowngm
	cp packaging/topdowngm/README.txt packaging/topdowngm/c64topdowngm.desktop packaging/topdowngm/install.sh "$pkg/"
	cp res/c64topdowngm.png "$pkg/c64topdowngm.png"
	chmod 755 "$pkg/c64topdowngm" "$pkg/install.sh"
	tar -C "$WORK" -czf "$DIST/c64topdowngm-linux-$name.tar.gz" "c64topdowngm-linux-$name"
done

macs="Silicon:arm64"
if [ "${MAC_INTEL:-}" = 1 ]; then
	macs="$macs Intel:amd64"
fi
for arch in $macs; do
	name=${arch%%:*}
	goarch=${arch##*:}
	echo "- macOS ($name)"
	GOOS=darwin GOARCH=$goarch go build -trimpath -ldflags "$LD" -o "$WORK/C64TopDownGM_$goarch" ./cmd/c64topdowngm
	python3 tools/macbundle.py "$WORK/C64TopDownGM_$goarch" res/c64topdowngm.png "$WORK/mac-$name" "$VNUM" "$APP" C64TopDownGM org.itdummkopfen.c64topdowngm >/dev/null
	cpu="Apple silicon / M chips"
	[ "$name" = Intel ] && cpu="Intel"
	sed -e "s|C64 DPainter|$APP|g" "packaging/macos/How to open.txt" | sed -e "s|{CPU}|$cpu|" -e "s|{OTHER}||" >"$WORK/mac-$name/How to open.txt"
	rm -f "$DIST/C64TopDownGM-macOS-$name.zip"
	(cd "$WORK/mac-$name" && zip -qry "../../C64TopDownGM-macOS-$name.zip" .)
done
rm -rf "$WORK"
ls -l "$DIST"/C64TopDownGM* "$DIST"/c64topdowngm*
