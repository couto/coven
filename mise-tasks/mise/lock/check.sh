#!/usr/bin/env bash
#MISE description="Check that mise.lock matches the tools in mise.toml"
set -euo pipefail

main() {
  mise lock --check --platform linux-x64,macos-arm64
}

main "$@"
