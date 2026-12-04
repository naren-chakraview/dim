#!/usr/bin/env bash
# Rebuilds the sandbox test fixtures from their .wat sources and rewrites fixtures.sha256.
# Needs wat2wasm (WABT). Set WAT2WASM to its path if it is not on PATH.
# The sandbox tests refuse any .wasm whose hash is not in fixtures.sha256, so run this after
# changing a .wat file and commit both the .wasm and the hash file.
set -euo pipefail
dir="$(cd "$(dirname "$0")/../internal/sandbox/testdata" && pwd)"
wat2wasm="${WAT2WASM:-wat2wasm}"
command -v "$wat2wasm" >/dev/null || { echo "wat2wasm not found: install WABT or set WAT2WASM" >&2; exit 1; }
cd "$dir"
: > fixtures.sha256
for src in *.wat; do
  out="${src%.wat}.wasm"
  "$wat2wasm" "$src" -o "$out"
  sha256sum "$out" >> fixtures.sha256
done
cat fixtures.sha256
