#!/usr/bin/env bash
#MISE description="Build all Go packages into dist/"
#MISE alias="build"
set -euo pipefail

main() {
  go build -o dist/ ./...
}

main "$@"
