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
trap 'rm -rf "$work"' EXIT
exe=wheel-of-zocken
case "$platform" in
  windows) exe=wheel-of-zocken.exe ;;
  darwin)
    exe="Wheel of Zocken.app/Contents/MacOS/wheel-of-zocken"
    mkdir -p "$work/Wheel of Zocken.app/Contents/MacOS"
    sed "s/@REVISION@/$revision/g" scripts/Info.plist > "$work/Wheel of Zocken.app/Contents/Info.plist"
    ;;
  linux) ;;
  *) exit 2 ;;
esac
GOOS="$platform" GOARCH="$arch" CGO_ENABLED=0 go build -ldflags "-X main.version=$revision" -trimpath -o "$work/$exe" .
cp README.md LICENSE "$work/"
mkdir -p "$work/licenses"
cp scripts/licenses/Go.txt "$work/licenses/Go.txt"
while read -r module directory; do
  cp "$directory/LICENSE" "$work/licenses/${module//\//_}.txt"
done < <(GOOS="$platform" GOARCH="$arch" CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . | sort -u)
(cd "$work" && zip -q -r "$repository/dist/wheel-of-zocken-$platform-$arch-$revision.zip" .)
