#!/usr/bin/env bash
#MISE description="Check dependencies for known vulnerabilities"
set -euo pipefail

main() {
  govulncheck ./...
}

main "$@"
