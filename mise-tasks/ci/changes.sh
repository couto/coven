#!/usr/bin/env bash
#MISE description="Report which check groups the changed files affect"
#USAGE flag "--base <sha>" env="BASE_SHA" help="Commit to diff from (all groups are affected when empty or all zeros)"
#USAGE flag "--head <sha>" env="HEAD_SHA" default="HEAD" help="Commit to diff to"
set -euo pipefail

CHECK_GROUPS="go workflows mise release renovate"

# Prints the extended regex of paths that affect a check group.
group_pattern() {
  case $1 in
  go) printf '%s' '\.go$|^go\.(mod|sum)$|^\.golangci\.yml$|^mise-tasks/(go|ollama)/|^mise\.(toml|lock)$|^\.github/workflows/ci\.yml$' ;;
  workflows) printf '%s' '^\.github/workflows/|^mise-tasks/(workflows|mise/pin)/|^mise\.(toml|lock)$' ;;
  mise) printf '%s' '^mise\.(toml|lock)$|^mise-tasks/|^hk\.pkl$|^\.editorconfig$|^\.github/workflows/ci\.yml$' ;;
  release) printf '%s' '^\.goreleaser\.yaml$|^release-please-config\.json$|^\.release-please-manifest\.json$|^mise\.(toml|lock)$|^mise-tasks/release/|^\.github/workflows/ci\.yml$' ;;
  renovate) printf '%s' '^\.github/renovate\.json5$|^\.github/workflows/(renovate|ci)\.yml$|^mise-tasks/renovate/' ;;
  esac
}

# Prints group=true|false for every group, given newline-separated paths.
# "*" as the file list marks every group as affected.
affected_groups() {
  local files="$1" group affected
  for group in $CHECK_GROUPS; do
    affected=false
    if [[ $files == "*" ]] || grep -Eq "$(group_pattern "$group")" <<<"$files"; then
      affected=true
    fi
    printf '%s=%s\n' "$group" "$affected"
  done
}

main() {
  local base="${usage_base:-}" head="${usage_head:-HEAD}" files result

  if [[ -z $base || $base =~ ^0+$ ]]; then
    files="*"
  else
    files="$(git diff --name-only "$base...$head")"
  fi

  result="$(affected_groups "$files")"
  printf '%s\n' "$result"
  if [[ -n ${GITHUB_OUTPUT:-} ]]; then
    printf '%s\n' "$result" >>"$GITHUB_OUTPUT"
  fi
}

main "$@"
