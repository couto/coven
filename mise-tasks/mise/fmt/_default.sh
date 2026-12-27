#!/usr/bin/env bash
#MISE description="Format mise config and task scripts"
set -euo pipefail

main() {
  mise fmt
  shfmt --write mise-tasks
}

main "$@"
