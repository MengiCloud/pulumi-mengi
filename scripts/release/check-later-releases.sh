#!/usr/bin/env bash
# Fails when a completed release is not merged into HEAD: a stable vX.Y.Z tag
# with its sdk/vX.Y.Z tag on the same commit. scripts/next-version.sh counts
# only such a pair as a release, so an unpaired or prerelease sdk/v* ref must
# not block one; it is a ref that needs maintainer reconciliation, not a
# release.
set -euo pipefail

cd "$(dirname "$0")/../.."
# Listed on its own, so that a failing git tag stops the script.
tags=$(git tag --list 'sdk/v*' --no-merged HEAD)
later=
for sdk_tag in $(grep -E '^sdk/v[0-9]+\.[0-9]+\.[0-9]+$' <<< "$tags" || true); do
  v_tag=${sdk_tag#sdk/}
  sdk_commit=$(git rev-parse -q --verify "$sdk_tag^{commit}" || true)
  v_commit=$(git rev-parse -q --verify "$v_tag^{commit}" || true)
  if [ -n "$sdk_commit" ] && [ "$sdk_commit" = "$v_commit" ]; then
    later="$later $v_tag"
  fi
done
if [ -n "$later" ]; then
  echo "$later released from a later commit: release main again." >&2
  exit 1
fi
