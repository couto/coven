#!/usr/bin/env bash
#MISE description="Add missing tools to mise.lock for the platforms CI and contributors use"
set -euo pipefail

main() {
  mise lock --platform linux-x64,macos-arm64
}

main "$@"
