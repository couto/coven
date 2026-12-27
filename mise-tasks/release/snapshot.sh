#!/usr/bin/env bash
#MISE description="Build release archives and SBOMs into dist/ without publishing or signing"
set -euo pipefail

main() {
  goreleaser release --snapshot --clean --skip=publish,sign
}

main "$@"
