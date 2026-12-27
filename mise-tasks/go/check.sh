#!/usr/bin/env bash
#MISE description="Run all Go checks"
#MISE alias="check"
#MISE depends=[
#MISE   "go:fmt:check",
#MISE   "go:tidy:check",
#MISE   "go:vet",
#MISE   "go:lint",
#MISE   "go:vuln",
#MISE   "go:test",
#MISE   "go:build",
#MISE ]
set -euo pipefail

main() {
  :
}

main "$@"
