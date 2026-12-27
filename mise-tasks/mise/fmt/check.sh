#!/usr/bin/env bash
#MISE description="Check mise config and task scripts are formatted"
set -euo pipefail

main() {
  mise fmt --check
  shfmt --diff mise-tasks
}

main "$@"
