#!/usr/bin/env bash
#MISE description="Build all Go packages"
#MISE alias="build"
set -euo pipefail

go build -o dist/ ./...
