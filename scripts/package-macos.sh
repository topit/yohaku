#!/bin/sh
# Build the macOS preview ZIP and drag-to-install disk image from one bundle.
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
sh scripts/build-macos.sh
app=build/Yohaku.app
# Ad-hoc signing is not Developer ID signing or notarization.
codesign --force --deep --sign - "$app"
codesign --verify --deep --strict "$app"
name="Yohaku-v$(cat VERSION)-macos-$(go env GOARCH)"
mkdir -p dist
if [ -n "${YOHAKU_UPDATE_PUBLIC_KEY:-}" ]; then
    COPYFILE_DISABLE=1 tar -czf "dist/Yohaku-v$(cat VERSION)-darwin-$(go env GOARCH)-update.tar.gz" -C build Yohaku.app
fi
temp=$(mktemp -d "$root/dist/.macos.XXXXXX")
trap 'rm -rf "$temp"' EXIT HUP INT TERM
mkdir "$temp/image"
ditto "$app" "$temp/image/Yohaku.app"
ln -s /Applications "$temp/image/Applications"
hdiutil create -srcfolder "$temp/image" -volname Yohaku -fs HFS+ -format UDZO "$temp/$name.dmg"
hdiutil verify "$temp/$name.dmg"
ditto -c -k --sequesterRsrc --keepParent "$app" "$temp/$name.zip"
unzip -tq "$temp/$name.zip"
for package in "$name.zip" "$name.dmg"; do
    (cd "$temp" && shasum -a 256 "$package" > "$package.sha256")
    mv -f "$temp/$package" "$temp/$package.sha256" dist/
    printf '%s\n' "dist/$package" "dist/$package.sha256"
done
