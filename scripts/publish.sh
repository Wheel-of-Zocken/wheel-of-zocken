#!/usr/bin/env bash
# Stage a release on the tested commit. Never overwrite published assets.
set -euo pipefail
version=$(scripts/ci-version.sh)
tag=v$version
if gh release view "$tag" --json isDraft,targetCommitish >existing.json; then
  jq -e --arg sha "$GITHUB_SHA" '.targetCommitish == $sha' existing.json
  if jq -e '.isDraft == false' existing.json; then
    gh release download "$tag" --dir published
    gpg --verify published/SHA256SUMS.asc published/SHA256SUMS
    (cd published && sha256sum -c SHA256SUMS)
    exit 0
  fi
else
  gh release create "$tag" --draft --target "$GITHUB_SHA" --title "Zockrad $version" --generate-notes
fi
(
  cd dist
  sha256sum -- * > ../SHA256SUMS
  mv ../SHA256SUMS .
  for file in SHA256SUMS latest.json; do
    gpg --batch --armor --detach-sign "$file"
  done
)
gh release upload "$tag" dist/* --clobber
gh release download "$tag" --dir staged
(cd staged && sha256sum -c ../dist/SHA256SUMS && gpg --verify latest.json.asc latest.json)
flags=()
if [[ $RELEASE_CHANNEL == alpha ]]; then flags+=(--prerelease); fi
gh release edit "$tag" --draft=false --latest=false "${flags[@]}"
