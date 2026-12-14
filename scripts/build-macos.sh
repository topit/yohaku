#!/bin/sh
# Local unsigned bundle. No signing, notarization, upload or installation.
set -eu
[ "$(uname -s)" = Darwin ] || { echo 'Run this script on macOS.' >&2; exit 1; }
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
version=$(cat VERSION)
printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || {
    echo 'VERSION must contain a numeric major.minor.patch version.' >&2
    exit 1
}
sh scripts/bootstrap.sh
app="$root/build/Yohaku.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
CGO_ENABLED=0 go build -trimpath -tags mygo_noinspector \
    -ldflags "-s -w -X github.com/egoist/mygo.production=1 $(sh scripts/update-flags.sh)" \
    -o "$app/Contents/MacOS/Yohaku" ./cmd/yohaku
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>Yohaku</string>
<key>CFBundleIdentifier</key><string>app.moeit.yohaku</string>
<key>CFBundleName</key><string>Yohaku</string>
<key>CFBundleDisplayName</key><string>Yohaku · 余白</string>
<key>CFBundleDevelopmentRegion</key><string>en</string>
<key>CFBundleLocalizations</key><array><string>en</string><string>zh-Hans</string></array>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>Yohaku.icns</string>
<key>CFBundleShortVersionString</key><string>$version</string>
<key>CFBundleVersion</key><string>$version</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT HUP INT TERM
iconset="$temp/Yohaku.iconset"
mkdir -p "$iconset"
for size in 16 32 128 256 512; do
    sips -z "$size" "$size" assets/icon.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
    double=$((size * 2))
    sips -z "$double" "$double" assets/icon.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$app/Contents/Resources/Yohaku.icns"
CGO_ENABLED=0 sh scripts/package-licenses.sh "$app/Contents/Resources"
plutil -lint "$app/Contents/Info.plist"
echo "$app"
