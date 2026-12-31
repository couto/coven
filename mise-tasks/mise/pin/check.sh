#!/usr/bin/env bash
#MISE description="Check the mise pin in the workflows against the release's build attestation"
set -euo pipefail

# update.sh takes the hash from the release's own SHASUMS256.txt. This check
# adds what that file can't prove: that mise's release workflow built the
# binary. It needs gh and a token (GH_TOKEN in CI).

workflows=(
  .github/workflows/ci.yml
  .github/workflows/pr-title.yml
  .github/workflows/release.yml
)

die() {
  printf '%s\n' "$*" >&2
  exit 1
}

# Prints the value of a top-level env key, such as PINNED_MISE_VERSION.
pin() {
  awk -v key="  $1:" 'index($0, key) == 1 { print $2 }' "$2"
}

sha256() {
  if command -v sha256sum >/dev/null; then
    sha256sum "$1" | awk '{ print $1 }'
  else
    shasum -a 256 "$1" | awk '{ print $1 }'
  fi
}

main() {
  local version sha file binary actual

  version="$(pin PINNED_MISE_VERSION "${workflows[0]}")"
  sha="$(pin PINNED_MISE_SHA256 "${workflows[0]}")"
  [[ -n $version && -n $sha ]] || die "No mise pin in ${workflows[0]}"

  for file in "${workflows[@]:1}"; do
    [[ "$(pin PINNED_MISE_VERSION "$file")" == "$version" && "$(pin PINNED_MISE_SHA256 "$file")" == "$sha" ]] ||
      die "The mise pin in ${file} differs from ${workflows[0]}"
  done

  # Global, so the EXIT trap can still read it after main returns.
  dir="$(mktemp -d)"
  trap 'rm -rf "$dir"' EXIT
  binary="${dir}/mise-v${version}-linux-x64"
  curl -fsSL -o "$binary" "https://github.com/jdx/mise/releases/download/v${version}/mise-v${version}-linux-x64"

  gh attestation verify "$binary" --repo jdx/mise \
    --signer-workflow jdx/mise/.github/workflows/release.yml >/dev/null

  actual="$(sha256 "$binary")"
  [[ $actual == "$sha" ]] || die "PINNED_MISE_SHA256 is ${sha}, but mise ${version} for linux-x64 is ${actual}"
  printf 'mise %s: attested by jdx/mise and matches the pinned SHA-256\n' "$version"
}

main "$@"
