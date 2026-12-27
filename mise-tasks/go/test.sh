#!/usr/bin/env bash
#MISE description="Run tests with the race detector"
#MISE alias="test"
#USAGE arg "[args]..." var=#true help="Extra arguments passed to go test, e.g. -run TestName"
set -euo pipefail

main() {
  go test -race "$@" ./...
}

main "$@"
