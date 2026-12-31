#!/usr/bin/env bash
#MISE description="Run go vet"
set -euo pipefail

main() {
  go vet -tags integration ./...
}

main "$@"
