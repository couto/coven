#!/usr/bin/env bash
#MISE description="Run golangci-lint with fixes"
set -euo pipefail

golangci-lint run --fix ./...
