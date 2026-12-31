#!/usr/bin/env bash
#MISE description="Pin mise in the workflows to a release and the SHA-256 of its linux-x64 binary"
#USAGE arg "<version>" help="mise release to pin, such as 2027.1.5"
set -euo pipefail

# Renovate runs this script after it bumps PINNED_MISE_VERSION, inside its own
# container, so it uses only bash, curl, awk and sed.

workflows=(
  .github/workflows/ci.yml
  .github/workflows/pr-title.yml
  .github/workflows/release.yml
)

die() {
  printf '%s\n' "$*" >&2
  exit 1
}

main() {
  local version="${1:-}"
  local sums sha file

  [[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "Not a mise version: ${version}"

  sums="$(curl -fsSL "https://github.com/jdx/mise/releases/download/v${version}/SHASUMS256.txt")"
  sha="$(awk -v name="./mise-v${version}-linux-x64" '$2 == name { print $1 }' <<<"$sums")"
  [[ $sha =~ ^[0-9a-f]{64}$ ]] || die "SHASUMS256.txt of mise ${version} has no linux-x64 binary"

  for file in "${workflows[@]}"; do
    sed -e "s/^\(  PINNED_MISE_VERSION:\).*/\1 ${version}/" \
      -e "s/^\(  PINNED_MISE_SHA256:\).*/\1 ${sha}/" \
      "$file" >"${file}.tmp"
    mv "${file}.tmp" "$file"
  done
  printf 'Pinned mise %s (%s)\n' "$version" "$sha"
}

main "$@"
