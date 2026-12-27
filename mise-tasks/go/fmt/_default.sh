#!/usr/bin/env bash
#MISE description="Format Go code"
#MISE alias="fmt"
set -euo pipefail

main() {
  gofmt -s -w .
}

main "$@"
