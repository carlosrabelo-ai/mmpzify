#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

cmd=(go vet ./...)
printf '%s\n' "${cmd[*]}"
"${cmd[@]}"
