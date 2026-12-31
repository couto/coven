#!/usr/bin/env bash
#MISE description="Validate the Renovate config with the Renovate image the workflow pins"
set -euo pipefail

# Uses the image from the Renovate workflow, so there is one pin to update and
# the validator matches the Renovate that runs. Needs docker.

workflow=.github/workflows/renovate.yml

die() {
  printf '%s\n' "$*" >&2
  exit 1
}

main() {
  local pin image

  pin="$(awk '$1 == "renovate-version:" { print $2 }' "$workflow")"
  [[ $pin =~ ^[0-9.]+@sha256:[0-9a-f]{64}$ ]] || die "No pinned renovate-version in ${workflow}"
  image="ghcr.io/renovatebot/renovate:${pin}"

  # The repository is mounted read-only; with no arguments the validator
  # checks the repository config files it finds, such as .github/renovate.json5.
  docker run --rm --volume "${PWD}:/repo:ro" --workdir /repo \
    --entrypoint renovate-config-validator "$image" --strict
}

main "$@"
