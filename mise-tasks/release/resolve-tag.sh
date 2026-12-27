#!/usr/bin/env bash
#MISE description="Resolve the release tag for the current commit or an explicit tag"
set -euo pipefail

repository="${REPOSITORY:-$(gh repo view --json nameWithOwner --jq .nameWithOwner)}"
head_sha="${HEAD_SHA:-$(git rev-parse HEAD)}"
tag=""
if [ -n "${DISPATCH_TAG:-}" ]; then
  if ! gh release view "$DISPATCH_TAG" --repo "$repository" >/dev/null; then
    printf 'No GitHub Release found for tag %s\n' "$DISPATCH_TAG" >&2
    exit 1
  fi
  tag="$DISPATCH_TAG"
elif [ -n "${RELEASE_TAG:-}" ]; then
  tag="$RELEASE_TAG"
else
  tags="$(gh api --paginate "repos/${repository}/tags" \
    --jq ".[] | select(.commit.sha == \"${head_sha}\") | .name")"
  while IFS= read -r candidate; do
    if [ -n "$candidate" ] && gh release view "$candidate" --repo "$repository" >/dev/null 2>&1; then
      tag="$candidate"
      break
    fi
  done <<< "$tags"
fi
if [ -n "$tag" ]; then
  printf 'tag=%s\n' "$tag"
  if [ -n "${GITHUB_OUTPUT:-}" ]; then
    printf 'tag=%s\n' "$tag" >> "$GITHUB_OUTPUT"
  fi
else
  printf 'No release tag found for commit %s\n' "$head_sha" >&2
fi
