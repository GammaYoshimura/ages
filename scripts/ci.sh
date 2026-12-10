#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "$0")/.."

./scripts/check-layout.sh
go build ./...

packages=$(go list ./...)
if [[ -n "$packages" ]]; then
  go vet ./...
  go test ./...
fi
