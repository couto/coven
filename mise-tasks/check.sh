#!/usr/bin/env bash
#MISE description="Run all Go checks"
#MISE depends=[
#MISE   "fmt:check",
#MISE   "tidy:check",
#MISE   "vet",
#MISE   "lint",
#MISE   "vuln",
#MISE   "test",
#MISE   "build",
#MISE ]
set -euo pipefail
