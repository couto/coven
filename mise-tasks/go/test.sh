#!/usr/bin/env bash
#MISE description="Run tests with the race detector"
#MISE alias="test"
set -euo pipefail

go test -race ./...
