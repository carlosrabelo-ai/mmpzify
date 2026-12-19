#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

dest="${HOME}/.local/bin/mmpzify"
printf '%s\n' "rm -f ${dest}"
rm -f "$dest"
