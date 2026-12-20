#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

printf '%s\n' "rm -f bin/mmpzify bin/mmpzify.exe *.out *.test coverage.html"
rm -f bin/mmpzify bin/mmpzify.exe ./*.out ./*.test coverage.html
find mmpzify -type f \( -name '*.out' -o -name '*.test' \) -delete
