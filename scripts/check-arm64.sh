#!/usr/bin/env bash
set -euo pipefail

binary=${1:?Indica el binario que quieres comprobar}
description=$(LC_ALL=C file -b -- "$binary")
case "$description" in
  'ELF 64-bit'*aarch64*'statically linked'*)
    printf '%s\n' "$description"
    ;;
  *)
    printf 'Se esperaba un binario Linux ARM64 estático: %s\n' "$description" >&2
    exit 1
    ;;
esac
