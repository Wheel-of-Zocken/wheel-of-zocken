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
GOOS="$platform" GOARCH="$arch" CGO_ENABLED=0 go build -tags noassets -ldflags "-X main.version=$revision -X github.com/syncthing/syncthing/lib/build.Version=v2.2.0" -trimpath -o "$work/$exe" .
cp README.md LICENSE "$work/"
mkdir -p "$work/licenses"
cp scripts/licenses/Go.txt "$work/licenses/Go.txt"
while read -r module directory; do
  matched=false
  for license in "$directory"/LICENSE* "$directory"/COPYING* "$directory"/NOTICE*; do
    if [[ -f $license ]]; then
      cp "$license" "$work/licenses/${module//\//_}-$(basename "$license").txt"
      matched=true
    fi
  done
  if [[ $matched != true ]]; then echo "Missing license for $module" >&2; exit 1; fi
done < <(GOOS="$platform" GOARCH="$arch" CGO_ENABLED=0 go list -tags noassets -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . | sort -u)
(cd "$work" && zip -q -r "$work/snapshot.zip" .)
mv "$work/snapshot.zip" "$repository/dist/wheel-of-zocken-$platform-$arch-$revision.zip"
