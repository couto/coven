#!/usr/bin/env bash
#MISE description="Check Go formatting"
set -euo pipefail

files="$(gofmt -s -l .)"
if [[ -n "$files" ]]; then
  printf '%s\n' "$files"
  exit 1
fi
