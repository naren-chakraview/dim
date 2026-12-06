#!/usr/bin/env bash
# Prints "true" when a change touches anything other than documentation, and "false" when every changed
# file is documentation. CI runs the full build and tests only for "true".
#
# Documentation: *.md anywhere, and the docs/, design/ and graphify-out/ folders. Everything else is code,
# including .github/ workflow files and the examples, which the tests read.
#
# Usage: code-changed.sh <base> [head]
# A missing or unknown base is treated as code, so a change that cannot be classified is tested.
set -euo pipefail

base="${1:-}"
head="${2:-HEAD}"
zero=0000000000000000000000000000000000000000

if [ -z "$base" ] || [ "$base" = "$zero" ] || ! git cat-file -e "$base^{commit}" 2>/dev/null; then
  echo true
  exit 0
fi

if ! files=$(git diff --name-only "$base...$head" 2>/dev/null); then
  echo true
  exit 0
fi

code=false
while IFS= read -r f; do
  [ -z "$f" ] && continue
  case "$f" in
    *.md | docs/* | design/* | graphify-out/*) ;;
    *) code=true; break ;;
  esac
done <<< "$files"

echo "$code"
