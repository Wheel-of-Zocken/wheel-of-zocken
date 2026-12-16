#!/usr/bin/env bash
# Rebuild both indexes from signed releases to avoid dropping the other channel.
set -euo pipefail
mkdir -p site
cp packaging/zockrad.asc site/
cp ui/mark.svg site/
# Legacy Wheel of Zocken v0.1.0 predates channel manifests and stays untouched.
gh api --paginate 'repos/{owner}/{repo}/releases?per_page=100' \
  --jq '.[] | select(.draft == false and any(.assets[]; .name == "latest.json.asc")) | .tag_name' > tags
version=$(scripts/ci-version.sh)
grep -Fx "v$version" tags
for channel in alpha stable; do
  pattern='^v[0-9]+\.[0-9]+\.[0-9]+'
  if [[ $channel == alpha ]]; then pattern+='-alpha\.[0-9]+'; fi
  tag=$(grep -E "$pattern"'$' tags | sort -V | tail -1 || true)
  [[ -n "$tag" ]] || continue
  dir=site/$channel
  mkdir -p "$dir"/{apt,rpm}
  gh release download "$tag" -D "$dir" -p 'latest.json*' -p '*.deb' -p '*.rpm'
  (
    cd "$dir"
    gpg --verify latest.json.asc latest.json
    jq -e --arg ver "${tag#v}" --arg channel "$channel" '.version==$ver and .channel==$channel' latest.json
    for f in *.deb *.rpm; do
      test "$(sha256sum "$f" | cut -d' ' -f1)" = "$(jq -er --arg name "$f" '.sha256[$name]' latest.json)"
    done
    mv ./*.deb apt/
    mv ./*.rpm rpm/
    (
      cd apt
      dpkg-scanpackages . /dev/null >Packages
      gzip -kn Packages
      apt-ftparchive release . >../Release
      mv ../Release .
      gpg --batch --clearsign -o InRelease Release
      gpg --batch --armor --detach-sign -o Release.gpg Release
      gpg --verify InRelease
    )
    createrepo_c rpm
    gpg --batch --armor --detach-sign rpm/repodata/repomd.xml
    gpg --verify rpm/repodata/repomd.xml.asc rpm/repodata/repomd.xml
  )
done
test "$(du -sb site | cut -f1)" -lt 1000000000
python3 scripts/downloads.py
