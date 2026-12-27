#!/usr/bin/env bash
#MISE description="Validate task definitions and run shellcheck on task scripts"
set -euo pipefail

main() {
  mise tasks validate
  shfmt -f mise-tasks | xargs shellcheck
}

main "$@"
