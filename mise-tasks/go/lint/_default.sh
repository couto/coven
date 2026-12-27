#!/usr/bin/env bash
#MISE description="Run golangci-lint"
#MISE alias="lint"
set -euo pipefail

golangci-lint run ./...
