#!/usr/bin/env bash
#MISE description="Check go.mod and go.sum are tidy"
set -euo pipefail

go mod tidy -diff
