#!/usr/bin/env bash
#MISE description="Validate task definitions and hk.pkl, and run shellcheck on task scripts"
set -euo pipefail

main() {
  mise tasks validate
  hk validate
  shfmt -f mise-tasks | xargs shellcheck
}

main "$@"
