#!/usr/bin/env bash
#MISE description="Check a pull request title is a Conventional Commit"
#USAGE flag "--title <title>" env="PR_TITLE" required=#true help="Pull request title; it becomes the squash commit that release-please reads"
set -euo pipefail

main() {
  cog verify "${usage_title:?}"
}

main "$@"
