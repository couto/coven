#!/usr/bin/env bash
#MISE description="Check Go formatting"
#USAGE arg "[paths]..." var=#true help="Files or directories to check (default: the whole module)"
set -euo pipefail

main() {
  local paths
  read -ra paths <<<"${usage_paths:-}"
  if ! golangci-lint fmt --diff ${paths[@]+"${paths[@]}"}; then
    printf 'Go files need formatting (run: mise run go:fmt)\n' >&2
    return 1
  fi
}

main "$@"
