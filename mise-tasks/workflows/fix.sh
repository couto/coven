#!/usr/bin/env bash
#MISE description="Apply the safe fixes from arbitre and zizmor to the workflows"
set -euo pipefail

# One after the other: both tools rewrite the same files.

main() {
  mise run workflows:arbitre --fix
  mise run workflows:zizmor --fix
}

main "$@"
