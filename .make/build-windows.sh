#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

mkdir -p bin
export CGO_ENABLED=0
export GOOS=windows
export GOARCH=amd64
cmd=(go build -o bin/mmpzify.exe ./mmpzify/cmd/mmpzify)
printf 'CGO_ENABLED=%s GOOS=%s GOARCH=%s %s\n' "$CGO_ENABLED" "$GOOS" "$GOARCH" "${cmd[*]}"
"${cmd[@]}"
