#!/usr/bin/env bash
# Build the embedded EasyTier helper on the target OS.
set -euo pipefail
platform=$1
arch=$2
dest=$3
root=$4
cpu=x86_64
if [[ $arch == arm64 ]];then cpu=aarch64;fi
suffix=
case $platform in
  darwin) target="$cpu-apple-darwin" ;;
  linux) target="$cpu-unknown-linux-gnu" ;;
  windows)
    target="$cpu-pc-windows-msvc"
    suffix=.exe
    export RUSTFLAGS="-C target-feature=+crt-static"
    ;;
esac
export CARGO_NET_GIT_FETCH_WITH_CLI=true
if [[ -n ${GITHUB_ACTIONS:-} ]]; then rustup target add "$target"; fi
cd overlay
if [[ $platform == windows ]]; then
  # The upstream build script assumes EasyTier is the Cargo workspace.
  # Resolve the import library from our pinned checkout instead.
  tmp=$(mktemp -d)
  trap 'rm -r "$tmp"' EXIT
  cargo metadata --format-version 1 --locked --filter-platform "$target" >"$tmp/deps.json"
  pnet=$(python3 ../scripts/windows-interfaces.py "$tmp" <"$tmp/deps.json" | tr -d '\r')
  libarch=$cpu
  if [[ $arch == arm64 ]];then libarch=arm64;fi
  easytier=$(python3 -c 'import json,sys,pathlib;print(next(pathlib.Path(p["manifest_path"]).parent for p in json.load(sys.stdin)["packages"] if p["name"]=="easytier"))' <"$tmp/deps.json" | tr -d '\r')
  cargo rustc --config "paths=['$pnet']" --release --locked --target "$target" -- -L "native=$easytier/third_party/$libarch"
else
  cargo build --release --locked --target "$target"
fi
cp "target/$target/release/zockrad-lan$suffix" "$dest/"
if [[ $platform == darwin ]];then codesign --force --sign - "$dest/zockrad-lan";fi
mkdir -p "$root/network-source"
cp -R src Cargo.lock Cargo.toml "$root/network-source/"
cargo metadata --format-version 1 --locked --filter-platform "$target" | python3 ../scripts/network-notices.py "$root" "$arch" "$platform"
if [[ $platform == windows ]];then
  cp ../scripts/windows-interfaces.py "$root/network-source/"
  curl --retry 3 -fsSL https://www.wintun.net/builds/wintun-0.14.1.zip -o "$tmp/tun.zip"
  echo "07c256185d6ee3652e09fa55c0b673e2624b565e02c4b9091c79ca7d2f24ef51  $tmp/tun.zip" | sha256sum --check
  python3 - "$tmp/tun.zip" "$arch" "$dest" "$root" <<'PYTHON'
from pathlib import Path
import sys
import zipfile

archive, arch, dest, root = sys.argv[1:]
with zipfile.ZipFile(archive) as z:
    (Path(dest) / "wintun.dll").write_bytes(z.read(f"wintun/bin/{arch}/wintun.dll"))
    (Path(root) / "licenses/Wintun.txt").write_bytes(z.read("wintun/LICENSE.txt"))
PYTHON
  if [[ $arch == amd64 ]]; then
    # Start without privileges or adapter creation to catch missing DLLs.
    output=$("$dest/zockrad-lan.exe" 2>&1 || true)
    if [[ $output != *"Start from Zockrad"* ]];then
      echo "Windows helper failed its startup check: $output" >&2
      exit 1
    fi
  fi
fi
