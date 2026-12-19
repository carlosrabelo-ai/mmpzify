#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

printf '%s\n' "fmt-check"
./.make/fmt-check.sh
printf '%s\n' "lint"
./.make/lint.sh
printf '%s\n' "test"
./.make/test.sh
