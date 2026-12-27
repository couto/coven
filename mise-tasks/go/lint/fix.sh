#!/usr/bin/env bash
#MISE description="Run golangci-lint with fixes"
#MISE alias="lint:fix"
#USAGE arg "[args]..." var=#true help="Extra arguments passed to golangci-lint run"
set -euo pipefail

main() {
  golangci-lint run --fix "$@" ./...
}

main "$@"
