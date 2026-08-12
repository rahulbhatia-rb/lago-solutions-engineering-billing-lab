#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/lab -scenario "${1:-examples/ai-api-hybrid.json}"
