#!/usr/bin/env bash
#MISE description="Tidy go.mod and go.sum"
#MISE alias="tidy"
set -euo pipefail

main() {
  go mod tidy
}

main "$@"
