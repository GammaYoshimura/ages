#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "$0")/.."

for directory in core server server/internal/{lobby,match,bots,push,store} \
  server/migrations client-web data tools deploy docs; do
  if [[ ! -d "$directory" ]]; then
    printf 'Falta el directorio %s\n' "$directory" >&2
    exit 1
  fi
done
