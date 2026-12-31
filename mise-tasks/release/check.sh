#!/usr/bin/env bash
#MISE description="Validate the GoReleaser and release-please configuration"
set -euo pipefail

main() {
  goreleaser check
  # release-please has no offline validator; at least catch broken JSON.
  jq empty release-please-config.json .release-please-manifest.json
}

main "$@"
