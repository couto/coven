#!/usr/bin/env bash
#MISE description="Resolve the release tag for the current commit or an explicit tag"
#USAGE flag "--repository <owner/repo>" env="REPOSITORY" help="GitHub repository in owner/repo format (defaults to the current gh repository)"
#USAGE flag "--head-sha <sha>" env="HEAD_SHA" help="Commit SHA to match release tags against (defaults to HEAD)"
#USAGE flag "--dispatch-tag <tag>" env="DISPATCH_TAG" help="Existing GitHub Release tag to validate for a manual dispatch"
#USAGE flag "--release-tag <tag>" env="RELEASE_TAG" help="Tag reported by release-please for this push"
set -euo pipefail

# Prints the first tag in $1 that also appears in $2 (both newline-separated).
first_released_tag() {
  local candidate
  while IFS= read -r candidate; do
    if [[ -n $candidate ]] && grep -Fxq -- "$candidate" <<<"$2"; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done <<<"$1"
  return 1
}

die() {
  printf '%s\n' "$*" >&2
  exit 1
}

emit() {
  printf 'tag=%s\n' "$1"
  if [[ -n ${GITHUB_OUTPUT:-} ]]; then
    printf 'tag=%s\n' "$1" >>"$GITHUB_OUTPUT"
  fi
}

main() {
  local dispatch_tag="${usage_dispatch_tag:-}"
  local release_tag="${usage_release_tag:-}"
  local repository head_sha tags released tag

  if [[ -n $dispatch_tag && -n $release_tag ]]; then
    die 'Specify only one of --dispatch-tag and --release-tag'
  fi

  if [[ -n $release_tag ]]; then
    emit "$release_tag"
    return
  fi

  repository="${usage_repository:-$(gh repo view --json nameWithOwner --jq .nameWithOwner)}"

  if [[ -n $dispatch_tag ]]; then
    gh release view "$dispatch_tag" --repo "$repository" >/dev/null ||
      die "No GitHub Release found for tag ${dispatch_tag}"
    emit "$dispatch_tag"
    return
  fi

  head_sha="${usage_head_sha:-$(git rev-parse HEAD)}"
  tags="$(gh api --paginate "repos/${repository}/tags" \
    --jq ".[] | select(.commit.sha == \"${head_sha}\") | .name")"
  released="$(gh api --paginate "repos/${repository}/releases" --jq '.[].tag_name')"

  if tag="$(first_released_tag "$tags" "$released")"; then
    emit "$tag"
  else
    printf 'No release tag found for commit %s\n' "$head_sha" >&2
  fi
}

main "$@"
