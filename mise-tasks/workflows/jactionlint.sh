#!/usr/bin/env bash
#MISE description="Lint GitHub Actions workflows with jactionlint"
set -euo pipefail

main() {
  jactionlint
}

main "$@"
