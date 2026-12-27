#!/usr/bin/env bash
#MISE description="Format Go code"
set -euo pipefail

gofmt -s -w .
