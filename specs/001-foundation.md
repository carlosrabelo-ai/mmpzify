# 001 — Foundation

- Status: `done`
- Depends on: `000`

## Goal

A contributor can build `bin/mmpzify` with `go build` and execute `bin/mmpzify --version` and `bin/mmpzify --help` with deterministic output and correct exit codes.

## Invariants

From [000-constitution.md](000-constitution.md):

- Go 1.23+ module using the `mmpzify/cmd` + `mmpzify/internal` layout.
- `mmpzify/cmd/mmpzify/main.go` is at most 50 lines and contains no conversion logic.
- Standard library only.
- CLI only; no GUI, TUI, or web server.
- Exit codes follow the global table.

Local invariants:

- `go.mod` is at the repository root and declares `module github.com/carlosrabelo/mmpzify`.
- All Go source lives under `mmpzify/`.
- Version text is defined once in `internal/version` and reused by version output.
- Bootstrap files at the repository root include `LICENSE`, `README.md`, and `README-PT.md` (stubs are enough in this spec; full README depth lands in `012`).
- A command name becomes recognized only when its implementing spec adds its dispatch case; before then it is treated as an unknown argument.

## Behavior

### Module

`go.mod`:

```go
module github.com/carlosrabelo/mmpzify

go 1.23
```

### Layout

```text
mmpzify/
├── cmd/
│   └── mmpzify/
│       └── main.go
└── internal/
    ├── cli/
    │   ├── cli.go
    │   └── cli_test.go
    └── version/
        └── version.go
```

### Entry point

`mmpzify/cmd/mmpzify/main.go`:

```go
package main

import (
    "os"

    "github.com/carlosrabelo/mmpzify/mmpzify/internal/cli"
)

func main() {
    os.Exit(cli.Run(os.Args[1:]))
}
```

### Version

`internal/version/version.go`:

```go
package version

const (
    Major  = 0
    Minor  = 1
    Patch  = 0
    String = "0.1.0"
)

// Full returns the complete version banner.
func Full() string { return "mmpzify " + String }
```

### CLI dispatch

`internal/cli/cli.go`:

```go
package cli

// Run dispatches a command line and returns the process exit code.
func Run(args []string) int

// VersionText returns the exact --version stdout line including newline.
func VersionText() string

// HelpText returns the exact --help stdout text.
func HelpText() string
```

Behavior:

| Arguments | stdout | Exit |
| --- | --- | ---: |
| `["--version"]` | `mmpzify 0.1.0\n` | 0 |
| `["--help"]` or `[]` | usage text | 0 |
| `["--unknown"]` | error on stderr | 2 |

Unknown-argument error, on stderr:

```text
mmpzify: unknown argument: <argument>
```

Usage text (`HelpText()`):

```text
Usage: mmpzify <command> [options]

Commands:
  inspect <file>       Print MOD header and sample summary
  plan <file>          Print flattened order, tempo, and events
  convert <file>       Convert a MOD file to .mmp
  --version            Print version
  --help               Print this help

Options:
  --output, -o <path>      Output .mmp path (default: <input dir>/<stem>/<stem>.mmp)
  --sample-dir <dir>       External WAV directory (default: output folder; explicit --output uses <output stem>.samples)
  --wav-rate <hz>          Override external WAV sample rate (0 = sample rate)
  --interp 0|1|2           AFP interpolation mode (default: 1)
  --assume-channels N      Override MOD channel count (1..32)
  --dxx-wrap               Wrap Dxx on the last order to order 0
  --max-rows N             Sequencer row safety limit (default: 1000000)
  --strict                 Promote warnings to errors
  --json                   Print machine-readable output
  --overwrite              Replace an existing output or sample file

Examples:
  mmpzify inspect song.mod
  mmpzify plan song.mod
  mmpzify convert song.mod
  mmpzify convert song.mod --output build/song.mmp
```

`--help` and `--version` output must be identical across runs.

## Acceptance

```bash
go build -o bin/mmpzify ./mmpzify/cmd/mmpzify
./bin/mmpzify --version
# stdout: mmpzify 0.1.0

./bin/mmpzify --help
# stdout: usage text, exit 0

./bin/mmpzify --unknown
# stderr: mmpzify: unknown argument: --unknown, exit 2

go test ./...
```

Named checks:

- `mmpzify/internal/cli/cli_test.go::TestVersion`
- `mmpzify/internal/cli/cli_test.go::TestHelp`
- `mmpzify/internal/cli/cli_test.go::TestUnknownArgument`

`TestVersion` and `TestHelp` assert that repeated calls return identical output through `VersionText()` and `HelpText()`. This is a pure prerequisite slice; the observable checkpoint is the built CLI.

## Out of scope

- Test/build harness and Makefile scripts (`002`).
- MOD parsing and `inspect` (`003`, `004`).
- Sequencing and `plan` (`005`).
- LMMS export and `convert` (`006`).
- Full README depth and bilingual docs (`012`).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 001.1 Create the Go module and CLI skeleton — `go.mod`, `mmpzify/cmd/mmpzify/main.go`, `mmpzify/internal/cli`, `mmpzify/internal/version`, `bin/.gitkeep`, and bootstrap `LICENSE`/`README.md`/`README-PT.md` exist; `go build ./mmpzify/...` succeeds.
- [x] 001.2 Implement `--version` — exact version string and exit `0`; `TestVersion` passes.
- [x] 001.3 Implement `--help` and empty-argument dispatch — exact usage text and exit `0`; `TestHelp` passes.
- [x] 001.4 Implement unknown-argument handling and exit-code mapping — exact stderr line and exit `2`; `TestUnknownArgument` passes.
