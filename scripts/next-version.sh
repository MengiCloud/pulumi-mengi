#!/usr/bin/env bash
# Prints the version the next release of the commit checked out gets, vX.Y.Z,
# on stdout, and what changed since the last release on stderr.
#
#   scripts/next-version.sh
#
# The last release is the highest vX.Y.Z tag on an ancestor of HEAD that has
# its sdk/vX.Y.Z tag on the same commit: the release workflow adds that one
# last, once everything is published, so a refused or unfinished release
# does not count. A tag on HEAD itself is the release being checked, not the last
# one. Without one, the first release is v0.1.0. Otherwise the terraform-provider-mengi module
# that provider/go.mod pins chooses, with its cmd/nextversion, by the largest
# change of two pairs:
#
#   1. this provider's Pulumi schema, at the last release and now;
#   2. the Terraform provider's surface (provider-schema.json) at the version
#      pinned at the last release and the one pinned now. A Pulumi schema
#      does not tell which arguments replace a resource; this does.
#
# The committed Pulumi schema is the one the plugin embeds and serves, and CI
# fails when it differs from what make generate writes.
set -euo pipefail

cd "$(dirname "$0")/.."
schema=provider/cmd/pulumi-resource-mengi/schema.json
tfmodule=github.com/MengiCloud/terraform-provider-mengi

# A shallow clone lacks the tags of earlier commits, and would release
# v0.1.0 again.
if [ "$(git rev-parse --is-shallow-repository)" != false ]; then
  echo "This clone is shallow: run git fetch --unshallow --tags and try again" >&2
  exit 1
fi
# Listed on its own, so that a failing git tag stops the script.
tags=$(git tag --list 'v*' --merged HEAD --no-contains HEAD)
last=
for tag in $(grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' <<< "$tags" | sort -V -r || true); do
  if [ "$(git rev-parse -q --verify "refs/tags/sdk/$tag^{commit}" || true)" = "$(git rev-parse "$tag^{commit}")" ]; then
    last=$tag
    break
  fi
done

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The tool is built first so that the module downloads it needs are not
# mixed into the list of changes.
(cd provider && go build -o "$tmp/nextversion" "$tfmodule/cmd/nextversion")

if [ -z "$last" ]; then
  "$tmp/nextversion"
  exit
fi

# surface <go.mod> prints the path of provider-schema.json in the Terraform
# provider version that go.mod pins.
surface() {
  local version dir
  version=$(go mod edit -json "$1" | jq -r --arg m "$tfmodule" '.Require[] | select(.Path == $m) | .Version')
  if [ -z "$version" ]; then
    echo "$1 pins no $tfmodule" >&2
    return 1
  fi
  dir=$(cd provider && go mod download -json "$tfmodule@$version" | jq -r .Dir)
  if [ ! -f "$dir/provider-schema.json" ]; then
    echo "$tfmodule@$version has no provider-schema.json to compare" >&2
    return 1
  fi
  echo "$dir/provider-schema.json"
}

git show "$last:$schema" > "$tmp/schema.json"
git show "$last:provider/go.mod" > "$tmp/go.mod"
old_surface=$(surface "$tmp/go.mod")
new_surface=$(surface provider/go.mod)

"$tmp/nextversion" -last "$last" "$tmp/schema.json" "$schema" "$old_surface" "$new_surface"
