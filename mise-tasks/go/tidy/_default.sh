#!/usr/bin/env bash
#MISE description="Tidy go.mod and go.sum"
set -euo pipefail

main() {
  go mod tidy
}

main "$@"
