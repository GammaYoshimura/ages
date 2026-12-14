#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "$0")/.."

./scripts/check-layout.sh

(cd client-web && npm ci && npm run test && npm run build)

node --test tools/editor-mapas/ui/*.test.mjs

unformatted=$(gofmt -l core server tools)
if [[ -n "$unformatted" ]]; then
  printf 'Ejecuta make fmt para formatear estos archivos:\n%s\n' "$unformatted" >&2
  exit 1
fi

make build vet lint test check-core-pure build-arm64
