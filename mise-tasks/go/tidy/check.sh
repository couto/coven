#!/usr/bin/env bash
#MISE description="Check go.mod and go.sum are tidy"
#MISE alias="tidy:check"
set -euo pipefail

main() {
  go mod tidy -diff
}

main "$@"
