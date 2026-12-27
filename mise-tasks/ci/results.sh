#!/usr/bin/env bash
#MISE description="Fail unless every job result is success or skipped"
#USAGE flag "--results <results>" env="RESULTS" required=#true help="Space-separated job results, e.g. from join(needs.*.result, ' ')"
set -euo pipefail

main() {
  local results="${usage_results:?}" result
  for result in $results; do
    case $result in
    success | skipped) ;;
    *)
      printf 'A required job ended with: %s\n' "$result" >&2
      return 1
      ;;
    esac
  done
  printf 'All jobs succeeded or were skipped: %s\n' "$results"
}

main "$@"
