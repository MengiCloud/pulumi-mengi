#!/usr/bin/env bash
# Installs the Pulumi CLI that CI tests with into $RUNNER_TEMP/pulumi, which it
# adds to the job's PATH, and the Terraform converter plugin that make
# generate turns the docs' examples into each language with. Both downloads
# are checked against their pinned SHA-256: a new converter can change the
# generated SDKs.
#
#   scripts/install-pulumi.sh
set -euo pipefail

pulumi_version=3.279.0
converter_version=1.4.0

arch=$(dpkg --print-architecture)
case "$arch" in
  amd64)
    pulumi_arch=x64
    pulumi_sha256=4aefe85aec249a7bfe6b6e49b89563cad2405b67eae91e2e45c6b1ce735d54b0
    converter_sha256=17f803f65ef4a953208bb891bdf5bb0bda024b3aabb93e446b6164eea820d69d ;;
  arm64)
    pulumi_arch=arm64
    pulumi_sha256=b7072aee58e0310bcd71cd848f8d2340258199d07b4e65657aa2d22ab598fbd9
    converter_sha256=f0e044175fe495d0b6f8ff4f59d035aa30995857597dc544d54d237bc911d0df ;;
  *) echo "no pinned Pulumi CLI for linux/$arch" >&2; exit 1 ;;
esac

download() { # download <url> <sha256> <file>
  curl --retry 5 --retry-delay 10 --retry-all-errors -fsSL -o "$3" "$1"
  echo "$2  $3" | sha256sum -c -
}

dir=${RUNNER_TEMP:-/tmp}
pulumi_archive=$(mktemp)
download "https://github.com/pulumi/pulumi/releases/download/v$pulumi_version/pulumi-v$pulumi_version-linux-$pulumi_arch.tar.gz" \
  "$pulumi_sha256" "$pulumi_archive"
tar -xzf "$pulumi_archive" -C "$dir"
rm -f "$pulumi_archive"
pulumi=$dir/pulumi/pulumi

converter_archive=$(mktemp --suffix .tar.gz)
download "https://github.com/pulumi/pulumi-converter-terraform/releases/download/v$converter_version/pulumi-converter-terraform-v$converter_version-linux-$arch.tar.gz" \
  "$converter_sha256" "$converter_archive"
"$pulumi" plugin install converter terraform "v$converter_version" --file "$converter_archive"
rm -f "$converter_archive"

if [ -n "${GITHUB_PATH:-}" ]; then
  echo "$dir/pulumi" >> "$GITHUB_PATH"
fi
"$pulumi" version
