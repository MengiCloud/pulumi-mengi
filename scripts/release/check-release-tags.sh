#!/usr/bin/env bash
# Checks the release tags on HEAD for the version being released, $1. A
# vX.Y.Z tag with its sdk/vX.Y.Z tag on the same commit is a completed
# release. A stray sdk/ ref on the commit must be reconciled before the
# version tag is pushed, or the pair would look completed before anything
# was published. A version tag alone on the commit is a retry of a failed
# release and stays allowed.
#
#   scripts/release/check-release-tags.sh vX.Y.Z
set -euo pipefail

cd "$(dirname "$0")/../.."
tag=${1:?usage: check-release-tags.sh vX.Y.Z}
head=$(git rev-parse HEAD)
sdk_commit=$(git rev-parse -q --verify "refs/tags/sdk/$tag^{commit}" || true)
v_commit=$(git rev-parse -q --verify "refs/tags/$tag^{commit}" || true)
if [ -n "$sdk_commit" ] && [ "$sdk_commit" = "$v_commit" ] && [ "$sdk_commit" = "$head" ]; then
  echo "$tag is released already." >&2
  exit 1
fi
if [ -n "$sdk_commit" ] && [ "$sdk_commit" = "$head" ]; then
  echo "sdk/$tag already names this commit without $tag: reconcile the stray SDK tag (delete it, or finish that release) before releasing $tag." >&2
  exit 1
fi
