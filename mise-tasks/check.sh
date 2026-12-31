#!/usr/bin/env bash
#MISE description="Run the Go, mise and release checks"
#MISE depends=["go:check", "mise:check", "release:check"]
set -euo pipefail

# workflows:check and renovate:check are left out: they need gh logged in
# and docker. Run them when you change workflows or the Renovate config.

main() {
  :
}

main "$@"
