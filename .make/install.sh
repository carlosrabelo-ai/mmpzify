#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

src="bin/mmpzify"
if [ ! -f "$src" ]; then
	printf '%s\n' "mmpzify: bin/mmpzify not found; run make build first" >&2
	exit 1
fi

dest_dir="${HOME}/.local/bin"
dest="${dest_dir}/mmpzify"
cmd=(install -m 755 "$src" "$dest")
printf '%s\n' "${cmd[*]}"
mkdir -p "$dest_dir"
"${cmd[@]}"
