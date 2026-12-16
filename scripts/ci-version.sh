#!/usr/bin/env bash
set -eu
base=$(cat VERSION)
[[ $base =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
case ${RELEASE_CHANNEL:-dev} in
  stable)
    if [[ $base == 0.0.0 ]]; then
      echo "Snapshot-only project. Set VERSION before requesting the first stable release." >&2
      exit 1
    fi
    echo "$base"
    ;;
  alpha) [[ ${GITHUB_RUN_NUMBER:?} =~ ^[0-9]+$ ]] && echo "$base-alpha.$GITHUB_RUN_NUMBER" ;;
  dev) git rev-parse --short HEAD ;;
  *) exit 1 ;;
esac
