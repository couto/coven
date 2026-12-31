#!/usr/bin/env bash
#MISE description="Format Go code"
set -euo pipefail

main() {
  gofmt -s -w .
}

main "$@"
