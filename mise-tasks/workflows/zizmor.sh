#!/usr/bin/env bash
#MISE description="Audit GitHub Actions workflows with zizmor"
set -euo pipefail

main() {
  zizmor --persona=auditor --no-progress .github/workflows
}

main "$@"
