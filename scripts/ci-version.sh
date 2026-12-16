#!/usr/bin/env bash
set -eu
base=$(cat VERSION)
[[ $base =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
case ${RELEASE_CHANNEL:-dev} in
  stable) echo "$base" ;;
  alpha) [[ ${GITHUB_RUN_NUMBER:?} =~ ^[0-9]+$ ]] && echo "$base-alpha.$GITHUB_RUN_NUMBER" ;;
  dev) git rev-parse --short HEAD ;;
  *) exit 1 ;;
esac
