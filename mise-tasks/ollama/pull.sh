#!/usr/bin/env bash
#MISE description="Download the model the integration tests use"
#MISE depends=["ollama:start"]
#USAGE flag "--model <tag>" env="COVEN_TEST_MODEL" required=#true help="Ollama model tag (set in mise.toml)"
#USAGE flag "--base-url <url>" env="OLLAMA_BASE_URL" default="http://127.0.0.1:11434" help="Ollama server address"
set -euo pipefail

main() {
  OLLAMA_HOST="${usage_base_url:?}" ollama pull "${usage_model:?}"
}

main "$@"
