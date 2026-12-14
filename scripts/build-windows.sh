#!/bin/sh
# Cross-build an unsigned Windows preview from Linux or macOS.
set -eu
case ${1-} in
    amd64|arm64) arch=$1 ;;
    *) echo 'Usage: sh scripts/build-windows.sh amd64|arm64 [--setup]' >&2; exit 1 ;;
esac
case ${2-} in
    '') ;;
    --setup) command -v makensis >/dev/null || { echo 'Install NSIS (makensis) to build Setup.' >&2; exit 1; } ;;
    *) echo 'Usage: sh scripts/build-windows.sh amd64|arm64 [--setup]' >&2; exit 1 ;;
esac
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
version=$(cat VERSION)
printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || {
    echo 'VERSION must contain a numeric major.minor.patch version.' >&2
    exit 1
}
sh scripts/bootstrap.sh
mkdir -p dist
temp=$(mktemp -d "$root/dist/.windows-$arch.XXXXXX")
trap 'rm -rf "$temp"' EXIT HUP INT TERM
mkdir "$temp/Yohaku"
export GOOS=windows GOARCH="$arch" CGO_ENABLED=0
go build -trimpath -tags mygo_noinspector \
    -ldflags "-s -w -X github.com/egoist/mygo.production=1 -H windowsgui $(sh scripts/update-flags.sh)" \
    -o "$temp/Yohaku/Yohaku.exe" ./cmd/yohaku
sh scripts/package-licenses.sh "$temp/Yohaku"
if [ -n "${YOHAKU_UPDATE_PUBLIC_KEY:-}" ]; then
    tar -czf "dist/Yohaku-v$version-windows-$arch-update.tar.gz" -C "$temp/Yohaku" Yohaku.exe LICENSE THIRD_PARTY_NOTICES.md licenses
fi
archive="Yohaku-v$version-windows-$arch.zip"
python3 - "$temp" "$archive" <<'PY'
import hashlib
from pathlib import Path
import sys
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

stage = Path(sys.argv[1])
archive = stage / sys.argv[2]
with ZipFile(archive, 'w') as bundle:
    for path in sorted((stage / 'Yohaku').rglob('*')):
        if path.is_file():
            # Stable entry names, timestamps and permissions across rebuilds.
            entry = ZipInfo(path.relative_to(stage).as_posix())
            entry.create_system = 3  # Unix permission format
            entry.external_attr = 0o100644 << 16
            bundle.writestr(entry, path.read_bytes(), compress_type=ZIP_DEFLATED)
with ZipFile(archive) as bundle:
    corrupt = bundle.testzip()
    if corrupt:
        raise SystemExit(f'Corrupt ZIP member: {corrupt}')
digest = hashlib.sha256(archive.read_bytes()).hexdigest()
archive.with_suffix('.zip.sha256').write_bytes(f'{digest}  {archive.name}\n'.encode('ascii'))
PY
if [ "${2-}" = --setup ]; then
    setup="${archive%.zip}-setup.exe"
    # The NSIS wizard uses x86 on both targets; the installed app is native.
    makensis -WX -V2 "-DARCH=$arch" "-DVERSION=$version" \
        "-DPAYLOAD=$temp/Yohaku" "-DOUTPUT=$temp/$setup" scripts/yohaku.nsi
    (cd "$temp" && shasum -a 256 "$setup" > "$setup.sha256")
    set -- "$archive" "$setup"
else
    set -- "$archive"
fi
for package do
    mv -f "$temp/$package" "$temp/$package.sha256" dist/
    printf '%s\n' "dist/$package" "dist/$package.sha256"
done
