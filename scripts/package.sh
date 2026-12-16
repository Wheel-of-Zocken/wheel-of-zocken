#!/usr/bin/env bash
# Build a portable release on a Unix build host.
set -euo pipefail
platform=${1:?windows, darwin or linux}
arch=${2:?amd64 or arm64}
repository=$(cd "$(dirname "$0")/.." && pwd)
cd "$repository"
revision=$(git rev-parse --short HEAD)
mkdir -p dist
work=$(mktemp -d)
resource=
trap 'rm -rf "$work"; if [[ -n "$resource" ]]; then rm -f "$resource"; fi' EXIT
cgo=0
flags=""
exe=wheel-of-zocken
case "$platform" in
  windows)
    exe=wheel-of-zocken.exe
    flags="-H=windowsgui"
    resource="mark_$$_windows_${arch}.syso"
    go run github.com/akavel/rsrc@v0.10.2 -arch "$arch" -ico scripts/mark.ico -o "$resource"
    ;;
  darwin)
    cgo=1
    mkdir -p "$work/Wheel of Zocken.app/Contents/Resources"
    cp scripts/mark.icns "$work/Wheel of Zocken.app/Contents/Resources/"
    exe="Wheel of Zocken.app/Contents/MacOS/wheel-of-zocken"
    mkdir -p "$work/Wheel of Zocken.app/Contents/MacOS"
    sed "s/@REVISION@/$revision/g" scripts/Info.plist > "$work/Wheel of Zocken.app/Contents/Info.plist"
    ;;
  linux) cp ui/mark.svg "$work/wheel-of-zocken.svg" ;;
  *) exit 2 ;;
esac
helperdir=$(dirname "$work/$exe")
scripts/network-helper.sh "$platform" "$arch" "$helperdir" "$work"
helperhash=$(python3 -c 'import hashlib,sys;print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$helperdir"/woz-lan*)
GOOS="$platform" GOARCH="$arch" CGO_ENABLED=$cgo go build -tags noassets -ldflags "$flags -X main.version=$revision -X main.helperHash=$helperhash -X github.com/syncthing/syncthing/lib/build.Version=v2.2.0" -trimpath -o "$work/$exe" .
if [[ $platform == darwin ]]; then
  codesign --force --sign - "$work/Wheel of Zocken.app"
fi
cp README.md LICENSE "$work/"
mkdir -p "$work/licenses"
cp scripts/licenses/Go.txt ui/fonts/*-LICENSE.txt "$work/licenses/"
if [[ $platform == windows ]]; then
  webview=$(go list -m -f '{{.Dir}}' github.com/jchv/go-webview2 | tr -d '\r')
  if command -v cygpath >/dev/null; then webview=$(cygpath -u "$webview"); fi
  cp "$webview/webviewloader/sdk/LICENSE.txt" "$work/licenses/WebView2Loader.txt"
fi
while read -r module directory; do
  directory=${directory%$'\r'}
  if command -v cygpath >/dev/null; then directory=$(cygpath -u "$directory"); fi
  matched=false
  for license in "$directory"/LICENSE* "$directory"/COPYING* "$directory"/NOTICE*; do
    if [[ -f $license ]]; then
      cp "$license" "$work/licenses/${module//\//_}-$(basename "$license").txt"
      matched=true
    fi
  done
  if [[ $matched != true ]]; then echo "Missing license for $module" >&2; exit 1; fi
done < <(GOOS="$platform" GOARCH="$arch" CGO_ENABLED=$cgo go list -tags noassets -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . | sort -u)
python3 -c 'import shutil,sys;shutil.make_archive(sys.argv[1],"zip",sys.argv[2])' "$repository/dist/wheel-of-zocken-$platform-$arch-$revision" "$work"
