#!/usr/bin/env bash
#MISE description="Check dependencies for known vulnerabilities"
#MISE alias="vuln"
set -euo pipefail

main() {
  govulncheck ./...
}

main "$@"
