#!/usr/bin/env bash
#MISE description="Format Go code"
#MISE alias="fmt"
set -euo pipefail

gofmt -s -w .
