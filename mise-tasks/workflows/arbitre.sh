#!/usr/bin/env bash
#MISE description="Lint GitHub Actions workflows with arbitre"
set -euo pipefail

main() {
  arbitre
}

main "$@"
