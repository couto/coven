#!/usr/bin/env bash
#MISE description="Run go vet"
#MISE alias="vet"
set -euo pipefail

go vet ./...
