#!/bin/sh
# Run from the repository root with the target environment of the build.
set -eu
resources=$1
cp -f LICENSE THIRD_PARTY_NOTICES.md "$resources/"
licenses="$resources/licenses"
# A rebuild may change linked modules; do not carry stale dependency notices.
rm -rf "$licenses"
mkdir -p "$licenses/go" "$licenses/mathjs" "$licenses/fonts"
cp -f internal/desktop/fonts/*-OFL.txt internal/desktop/fonts/README.md "$licenses/fonts/"
cp -f internal/mathnote/vendor/LICENSE internal/mathnote/vendor/NOTICE \
    internal/mathnote/vendor/math.js.LICENSE.txt \
    internal/mathnote/vendor/THIRD_PARTY_LICENSES.txt "$licenses/mathjs/"
goLicense="$(go env GOROOT)/LICENSE"
[ -f "$goLicense" ] || goLicense="$(go env GOROOT)/../LICENSE" # Homebrew
cp -f "$goLicense" "$licenses/go/"
root=$(pwd)
modules=$(go list -tags mygo_noinspector -deps -f '{{if .Module}}{{.Module.Dir}}{{end}}' ./cmd/yohaku)
printf '%s\n' "$modules" | sort -u | while IFS= read -r dir; do
    [ -n "$dir" ] && [ "$dir" != "$root" ] || continue
    target="$licenses/$(basename "$dir")"
    mkdir -p "$target"
    for file in "$dir"/LICENSE* "$dir"/NOTICE* "$dir"/THIRD_PARTY_NOTICES*; do
        [ ! -f "$file" ] || cp -f "$file" "$target/"
    done
done
