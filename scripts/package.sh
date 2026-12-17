#!/usr/bin/env bash
# Build a portable release on a Unix build host.
set -euo pipefail
platform=${1:?windows, darwin or linux}
arch=${2:?amd64 or arm64}
repository=$(cd "$(dirname "$0")/.." && pwd)
cd "$repository"
revision=$(scripts/ci-version.sh)
mkdir -p dist
work=$(mktemp -d)
resource=
trap 'rm -rf "$work"; if [[ -n "$resource" ]]; then rm -f "$resource"; fi' EXIT
cgo=0
flags=""
exe=zockrad
case "$platform" in
  windows)
    exe=zockrad.exe
    flags="-H=windowsgui"
    resource="mark_$$_windows_${arch}.syso"
    go run github.com/akavel/rsrc@v0.10.2 -arch "$arch" -ico scripts/mark.ico -o "$resource"
    ;;
  darwin)
    cgo=1
    mkdir -p "$work/Zockrad.app/Contents/Resources"
    cp scripts/mark.icns "$work/Zockrad.app/Contents/Resources/"
    exe="Zockrad.app/Contents/MacOS/zockrad"
    mkdir -p "$work/Zockrad.app/Contents/MacOS"
    sed "s/@REVISION@/$revision/g;s/@BASE@/$(cat VERSION)/g;s/@BUILD@/${GITHUB_RUN_NUMBER:-1}/g" scripts/Info.plist > "$work/Zockrad.app/Contents/Info.plist"
    ;;
  linux) cp ui/mark.svg "$work/zockrad.svg" ;;
  *) exit 2 ;;
esac
helperdir=$(dirname "$work/$exe")
scripts/network-helper.sh "$platform" "$arch" "$helperdir" "$work"
if [[ $platform == windows ]];then
  driverhash=$(python3 -c 'import hashlib,sys,pathlib
root=pathlib.Path(sys.argv[1])
dll=(root/"wintun.dll").read_bytes()
driver=(root/"WinDivert64.sys").read_bytes() if sys.argv[2]=="amd64" else b""
print(hashlib.sha256(len(dll).to_bytes(4,"big")+dll+driver).hexdigest())' "$work" "$arch")
  flags+=" -X main.driverHash=$driverhash"
fi
helperhash=$(python3 -c 'import hashlib,sys;print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$helperdir"/zockrad-lan*)
GOOS="$platform" GOARCH="$arch" CGO_ENABLED=$cgo go build -tags noassets -ldflags "$flags -X main.delivery=direct -X main.version=$revision -X main.helperHash=$helperhash -X github.com/syncthing/syncthing/lib/build.Version=v2.2.0" -trimpath -o "$work/$exe" .
if [[ $platform == darwin ]]; then
  codesign --force --sign - "$work/Zockrad.app"
fi
cp README.md LICENSE AGENTS.md "$work/"
mkdir -p "$work/packaging"
cp packaging/zockrad.asc "$work/packaging/"
cp -r docs "$work/"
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
python3 -c 'import shutil,sys;shutil.make_archive(sys.argv[1],"zip",sys.argv[2])' "$repository/dist/zockrad-$platform-$arch-$revision" "$work"
if [[ $platform == darwin ]]; then
  codesign --verify --deep --strict "$work/Zockrad.app"
  dmg="$repository/dist/zockrad-darwin-$arch-$revision.dmg"
  hdiutil create -quiet -volname Zockrad -srcfolder "$work" -format UDZO "$dmg"
  hdiutil verify "$dmg"
fi
