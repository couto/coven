#!/usr/bin/env bash
#MISE description="Run integration tests against the model served by Ollama"
#MISE depends=["ollama:pull"]
#USAGE arg "[args]..." var=#true help="Extra arguments passed to go test, e.g. -run TestName"
set -euo pipefail

main() {
  # -count=1 skips the test cache: results depend on the model, not just code.
  go test -tags integration -count=1 "$@" ./...
}

main "$@"
