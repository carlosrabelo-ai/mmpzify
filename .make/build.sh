#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

"${root}/.make/build-linux.sh"
"${root}/.make/build-windows.sh"
