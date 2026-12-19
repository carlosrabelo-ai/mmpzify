#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

mapfile -t files < <(find mmpzify -type f -name '*.go' | sort)
if [ "${#files[@]}" -eq 0 ]; then
	exit 0
fi

printf 'gofmt -l %s\n' "${files[*]}"
unformatted="$(gofmt -l "${files[@]}")"
if [ -n "$unformatted" ]; then
	printf '%s\n' "$unformatted"
	exit 1
fi
