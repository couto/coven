#!/usr/bin/env bash
#MISE description="Lint GitHub Actions workflows with arbitre"
#USAGE flag "--fix" help="Apply arbitre's safe fixes"
#USAGE flag "--format <format>" default="text" help="Output format, such as gcc for editors and hk"
#USAGE arg "[paths]..." var=#true help="Files to check (default: the repository's workflows and actions.lock)"
set -euo pipefail

main() {
  local args=(--format "${usage_format:-text}")
  if [[ ${usage_fix:-false} == true ]]; then
    args+=(--fix)
  fi
  local paths
  read -ra paths <<<"${usage_paths:-}"
  arbitre "${args[@]}" ${paths[@]+"${paths[@]}"}
}

main "$@"
