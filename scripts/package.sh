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
upstream=${platform/darwin/macos}
engine=syncthing
ext=zip
if [[ $platform == linux ]]; then ext=tar.gz; fi
if [[ $platform == windows ]]; then engine=syncthing.exe; fi
archive="syncthing-$upstream-$arch-v2.2.0.$ext"
mkdir "$work/upstream"
(
  cd "$work/upstream"
  curl -fsSL --retry 3 -o "$archive" "https://github.com/syncthing/syncthing/releases/download/v2.2.0/$archive"
  awk -v file="$archive" '$2 == file' "$repository/scripts/syncthing.sha256" | sha256sum -c -
  if [[ $ext == zip ]]; then unzip -q "$archive"; else tar -xzf "$archive"; fi
  install -m755 "$(find . -type f -name "$engine" -print -quit)" "$(dirname "$work/$exe")/$engine"
  cp "$(find . -name LICENSE.txt -print -quit)" "$work/licenses/Syncthing.txt"
  cp "$(find . -name AUTHORS.txt -print -quit)" "$work/licenses/Syncthing-authors.txt"
)
rm -r "$work/upstream"
(cd "$work" && zip -q -r "$repository/dist/wheel-of-zocken-$platform-$arch-$revision.zip" .)
