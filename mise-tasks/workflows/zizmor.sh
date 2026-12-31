#!/usr/bin/env bash
#MISE description="Audit GitHub Actions workflows with zizmor"
#USAGE flag "--fix" help="Apply zizmor's safe fixes"
#USAGE arg "[paths]..." var=#true help="Workflow files or directories (default: .github/workflows)"
set -euo pipefail

# Auditor is zizmor's strictest persona: it reports everything, including
# findings that are likely false positives.

main() {
  local args=(--persona=auditor --no-progress)
  if [[ ${usage_fix:-false} == true ]]; then
    args+=(--fix)
  fi
  local paths
  read -ra paths <<<"${usage_paths:-.github/workflows}"
  zizmor "${args[@]}" "${paths[@]}"
}

main "$@"
