#!/usr/bin/env bash
#MISE description="Check Go formatting"
#MISE alias="fmt:check"
set -euo pipefail

main() {
  local unformatted
  unformatted="$(gofmt -s -l .)"
  if [[ -n $unformatted ]]; then
    printf 'These files need gofmt -s (run: mise run go:fmt):\n%s\n' "$unformatted" >&2
    return 1
  fi
}

main "$@"
