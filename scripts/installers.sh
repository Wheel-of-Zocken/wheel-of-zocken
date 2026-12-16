#!/usr/bin/env bash
# Run on Linux. Package the exact tested binaries, including the hashed helper.
set -euo pipefail
version=$(scripts/ci-version.sh)
pkgversion=${version/-alpha./~alpha.}
out=$PWD/dist
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
for arch in "${@:-amd64}"; do
  case $arch in
    amd64) cpu=x86_64 ;;
    arm64) cpu=aarch64 ;;
    *) exit 2 ;;
  esac
  tree=$work/$arch
  app=$tree/opt/zockrad
  mkdir -p "$app" "$tree/usr/bin"
  unzip -q "$out/zockrad-linux-$arch-$version.zip" -d "$app"
  test -x "$app/zockrad-lan"
  test -x "$app/zockrad"
  ln -s /opt/zockrad/zockrad "$tree/usr/bin/zockrad"
  install -Dm644 packaging/zockrad.desktop "$tree/usr/share/applications/zockrad.desktop"
  install -Dm644 ui/mark.svg "$tree/usr/share/icons/hicolor/scalable/apps/zockrad.svg"
  rpmbuild -bb --target "$cpu" --define "_topdir $work/rpm-$arch" \
    --define "appversion $pkgversion" --define "source_tree $tree" packaging/zockrad.spec
  rpmfile="$out/zockrad-linux-$arch-$version.rpm"
  cp "$work/rpm-$arch/RPMS/$cpu/"*.rpm "$rpmfile"
  rpm -qpl "$rpmfile" | grep -Fx /opt/zockrad/zockrad-lan
  mkdir -p "$tree/DEBIAN"
  cat >"$tree/DEBIAN/control" <<CONTROL
Package: zockrad
Version: $pkgversion
Architecture: $arch
Maintainer: Zockrad <packages@zockrad.invalid>
Recommends: libwebkit2gtk-4.1-0
Description: Zockrad LAN party companion
CONTROL
  deb="$out/zockrad-linux-$arch-$version.deb"
  dpkg-deb --root-owner-group -Zxz -z3 --build "$tree" "$deb"
  test "$(dpkg-deb -f "$deb" Version)" = "$pkgversion"
  win=$work/win-$arch
  mkdir -p "$win/files"
  unzip -q "$out/zockrad-windows-$arch-$version.zip" -d "$win/files"
  cp packaging/windows.nsi scripts/mark.ico "$win"
  (
    cd "$win"
    python3 - <<'PY'
from pathlib import Path
base = Path('files')
with open('files.nsh','w',encoding='utf-8-sig') as f:
    for p in sorted(base.rglob('*'), reverse=True):
        name = str(p.relative_to(base)).replace('/', chr(92)).replace('$','$$')
        print('RMDir' if p.is_dir() else 'Delete', '"$INSTDIR' + chr(92) + name + '"', file=f)
PY
    makensis -V2 "-DVERSION=$version" "-DOUTPUT=$out/zockrad-windows-$arch-$version-setup.exe" windows.nsi
  )
done
