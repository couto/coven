#!/usr/bin/env bash
#MISE description="Format Go code with gofumpt and goimports"
#USAGE arg "[paths]..." var=#true help="Files or directories to format (default: the whole module)"
set -euo pipefail

# golangci-lint runs the formatters configured in .golangci.yml, so this,
# the git hook and CI format the same way.

main() {
  local paths
  read -ra paths <<<"${usage_paths:-}"
  golangci-lint fmt ${paths[@]+"${paths[@]}"}
}

main "$@"
