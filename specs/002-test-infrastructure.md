# 002 — Test infrastructure

- Status: `specified`
- Depends on: `001`

## Goal

A contributor can run `make test` and `make quality` and get a deterministic pass/fail signal for the Go module, formatting, and vet checks.

## Invariants

From [000-constitution.md](000-constitution.md):

- Go 1.23+ and standard library only.
- No GUI, TUI, or network dependency.
- `make quality` is the release gate.
- Tests are deterministic and table-driven where applicable.
- Test fixtures live under `testdata/`.
- Output writing is atomic and generated output is deterministic.

Local invariants:

- `002` depends only on `001`.
- Feature specs add tests to this harness; they do not create a second harness.
- Test files live beside the package under test and use `_test.go`.
- No external test framework is required.

## Behavior

### Make targets

`Makefile` exposes:

| Target | Behavior |
| --- | --- |
| `make help` | Print target summary |
| `make build` | Build `bin/mmpzify` |
| `make test` | Run `go test -v ./...` |
| `make lint` | Run `go vet ./...` |
| `make fmt` | Run `gofmt -w` on Go files |
| `make fmt-check` | Fail if `gofmt -l` prints any file |
| `make quality` | `fmt-check` + `lint` + `test` |
| `make clean` | Remove `bin/` binary and test artifacts (keeping `bin/.gitkeep`) |
| `make install` | Install `bin/mmpzify` to `~/.local/bin` |
| `make uninstall` | Remove the installed binary from `~/.local/bin` |

`make build` runs:

```bash
go build -o bin/mmpzify ./mmpzify/cmd/mmpzify
```

`make test` runs:

```bash
go test -v ./...
```

### `.make/` helpers

```text
.make/
├── build.sh
├── test.sh
├── lint.sh
├── fmt.sh
├── fmt-check.sh
├── quality.sh
├── clean.sh
├── install.sh
└── uninstall.sh
```

Each script starts with `#!/usr/bin/env bash` and `set -euo pipefail`, resolves the repository root from its own location, prints the command it runs, and exits with the child status. `install.sh` requires a prior `make build` and errors with a hint when `bin/mmpzify` is missing.

### Test layout

```text
mmpzify/
├── internal/cli/cli_test.go
├── internal/version/version_test.go
└── ...
testdata/
├── mod/
└── golden/
```

Tests use the standard `testing` package. Table-driven form:

```go
func TestVersion(t *testing.T) {
    tests := []struct {
        name string
        args []string
        want int
    }{
        {"version", []string{"--version"}, 0},
        {"help", []string{"--help"}, 0},
        {"unknown", []string{"--bogus"}, 2},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := cli.Run(tt.args); got != tt.want {
                t.Fatalf("Run(%v) = %d, want %d", tt.args, got, tt.want)
            }
        })
    }
}
```

CLI tests capture stdout/stderr through an injected writer or by calling pure helpers such as `cli.VersionText()` and `cli.HelpText()`; tests must not depend on process-level redirection.

### `.gitignore`

`.gitignore` uses bannered sections (`SECRETS`, `GO`, `EDITORS`, `OS`) and ignores:

```text
bin/*
!bin/.gitkeep
dist/
/mmpzify
!/mmpzify/
build/
*.out
*.test
coverage.html
```

`git check-ignore -v mmpzify/cmd/mmpzify/main.go` must print nothing.

### CI contract

The CI job runs:

```bash
make quality
```

and uploads test logs on failure. No feature spec may add a separate CI entry point.

## Acceptance

```bash
make help
make build
make test
make fmt-check
make lint
make quality
make clean
git check-ignore -v mmpzify/cmd/mmpzify/main.go   # must print nothing
git status --short                              # no generated artifacts after quality
grep -L '^#!/usr/bin/env bash' .make/*.sh       # must print nothing
```

Named checks:

- `mmpzify/internal/cli/cli_test.go::TestVersion`
- `mmpzify/internal/cli/cli_test.go::TestHelp`
- `mmpzify/internal/cli/cli_test.go::TestUnknownArgument`
- `mmpzify/internal/version/version_test.go::TestFull`

Human checkpoints: `make quality` exits 0 and prints one summary line per stage; `make install` then `make uninstall` creates and removes `~/.local/bin/mmpzify` (or use `HOME` in a temporary directory).

## Out of scope

- MOD parsing (`003`).
- Sequencing and `plan` (`005`).
- LMMS export and `convert` (`006`).
- Documentation (`012`).
- Debian packaging.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] 002.1 Add the Makefile and `.make/` scripts — `make help`, `make build`, `make fmt-check`, `make lint`, and `make clean` work from a clean checkout.
- [ ] 002.2 Add CLI dispatch tests — `TestVersion`, `TestHelp`, and `TestUnknownArgument` pass with exact strings and exit codes.
- [ ] 002.3 Add the version package test — `TestFull` passes for `mmpzify 0.1.0`.
- [ ] 002.4 Add the `.gitignore` — `bin/*`, `!bin/.gitkeep`, `build/`, `*.out`, `*.test`, and `coverage.html`; `git check-ignore` and `git status` checks pass.
- [ ] 002.5 Wire the quality gate and CI contract — `make quality` runs fmt-check, vet, and tests; it exits non-zero on any failure.
- [ ] 002.6 Add install/uninstall targets — `make install` copies `bin/mmpzify` to `~/.local/bin`, and `make uninstall` removes it.
