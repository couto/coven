#!/usr/bin/env bash
#MISE description="Run go vet"
#MISE alias="vet"
set -euo pipefail

main() {
  go vet -tags integration ./...
}

main "$@"
