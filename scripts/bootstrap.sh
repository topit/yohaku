#!/bin/sh
# Reproduce the narrowly patched dependency without editing the module cache.
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mygo=$(awk '$1 == "github.com/egoist/mygo" {print $2}' go.mod)
[ -n "$mygo" ] || { echo 'MyGo version missing from go.mod.' >&2; exit 1; }
set -- patches/mygo-editor-policy.patch patches/mygo-line-dividers.patch \
    patches/mygo-richtext-transfer.patch patches/mygo-editor-hit-test.patch patches/mygo-inlay-padding.patch \
    patches/mygo-scrollbar-caret.patch patches/mygo-comments.patch patches/mygo-editor-paste.patch
patches=$(cat "$@")
stamp=$(printf '%s\n' "$mygo" "$patches" | cksum)
if [ -f .deps/mygo/.yohaku-patch ]; then
    if [ "$(cat .deps/mygo/.yohaku-patch)" = "$stamp" ]; then exit 0; fi
    echo 'Refreshing disposable MyGo cache for the updated patches.'
else
    [ ! -e .deps/mygo ] || { echo '.deps/mygo already exists without a patch stamp.' >&2; exit 1; }
fi
src=$(go mod download -json "github.com/egoist/mygo@$mygo" | python3 -c 'import json,sys; print(json.load(sys.stdin)["Dir"])')
mkdir -p .deps
temp=$(mktemp -d "$root/.deps/mygo.XXXXXX")
trap 'rm -rf "$temp"' EXIT HUP INT TERM
cp -R "$src/." "$temp/"
chmod -R u+w "$temp"
for file do
    patch -s -F 0 -p1 -d "$temp" < "$file"
done
printf '%s\n' "$stamp" > "$temp/.yohaku-patch"
# Only a cache bearing our stamp can reach this point. Prepare the replacement
# completely before removing it; authored changes belong in patches/.
[ ! -e .deps/mygo ] || rm -rf .deps/mygo
mv "$temp" .deps/mygo
echo "MyGo $mygo + local editor patches ready."
