#!/usr/bin/env bash
#MISE description="Start the Ollama server in the background unless one is already running"
#USAGE flag "--base-url <url>" env="OLLAMA_BASE_URL" default="http://127.0.0.1:11434" help="Address the server listens on"
set -euo pipefail

die() {
  printf '%s\n' "$*" >&2
  exit 1
}

is_ready() {
  curl --silent --fail --max-time 2 "$1/api/version" >/dev/null
}

main() {
  local base_url="${usage_base_url:?}"
  local log="${TMPDIR:-/tmp}/coven-ollama.log"

  if is_ready "$base_url"; then
    printf 'Ollama is already running at %s\n' "$base_url"
    return
  fi

  OLLAMA_HOST="$base_url" nohup ollama serve >"$log" 2>&1 &

  for _ in $(seq 1 30); do
    if is_ready "$base_url"; then
      printf 'Ollama started at %s (log: %s)\n' "$base_url" "$log"
      return
    fi
    sleep 1
  done
  die "Ollama did not start within 30 seconds; see ${log}"
}

main "$@"
