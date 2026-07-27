#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../frontend" && npx vitest run
cd "$(dirname "$0")/../backend" && go build ./... && go vet ./...
