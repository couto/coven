#!/usr/bin/env bash
#MISE description="Run golangci-lint with fixes"
#MISE alias="lint:fix"
set -euo pipefail

golangci-lint run --fix ./...
