# 014 — Multi-file convert

- Status: `done`
- Depends on: `013`

## Goal

A user can run `mmpzify convert ~/mod/*.mod --overwrite` (shell-expanded multiple MOD paths) and convert every listed MOD file into its own `.mmp` project and external WAV sample directory.

## Invariants

From [000-constitution.md](000-constitution.md):

- Output remains `.mmp` schema 1.2 with external 16-bit PCM WAV samples and absolute `src` paths.
- Per-file conversion, diagnostics, strict promotion, atomic writes, determinism, and exit codes are those of `006`–`013`.
- Every input is converted independently; one input's failure does not rewrite or corrupt another input's output.
- Shell glob expansion is performed by the shell before `mmpzify` starts; the binary does not expand wildcard strings itself.
- Single-input behavior and output format remain unchanged.

Local invariants:

- Positional inputs are processed in command-line order.
- With multiple inputs and no `--output`, each input uses the default output rule `<input dir>/<stem>/<stem>.mmp` inside a folder named after that input stem.
- With multiple inputs and no `--sample-dir`, each output uses its own default output folder `<input dir>/<stem>/` as the sample directory, so WAVs sit directly beside that input's `.mmp`.
- `--output`/`-o` is valid only with exactly one input.
- A usage error aborts the entire invocation before any file is written; a per-input conversion error is reported and processing continues with the remaining inputs.
- The process exit code is `0` only when every input succeeds; otherwise it is the exit code of the first failed input in argument order.

## Behavior

### Command line

```bash
mmpzify convert <file> [<file>...] [options]
```

- Zero positional inputs keeps the existing error: `mmpzify: convert requires an input`, exit `2`.
- One positional input follows the existing single-file contract from `006`–`013` unchanged.
- Multiple positional inputs are accepted as shell-expanded file paths; options may appear before, between, or after positional inputs, in any order, as in the existing parser.
- If `--output`/`-o` is supplied together with more than one input, print exactly:

```text
mmpzify: --output requires a single input
```

on stderr and exit `2`, writing no file.

- If any positional input path exists and is a directory, print the existing error `mmpzify: directory inputs are not supported` on stderr and exit `2`, writing no file. This check runs before converting any input.
- Unknown flags and missing/invalid flag values keep their existing messages and exit `2` before any conversion.
- `--help` keeps the existing command list and flags; its convert line becomes `  convert <file>...    Convert one or more MOD files to .mmp`.

Flags shared across all inputs:

- `--overwrite` applies independently to each input's output `.mmp` and WAV files.
- `--strict`, `--json`, `--interp`, `--assume-channels`, `--dxx-wrap`, `--max-rows`, and `--wav-rate` apply to each input.
- `--sample-dir <dir>` applies to all inputs; each input still uses its own input basename as `SourceName`, so WAV names are `<input stem>_S%02d.wav` in the shared directory. Existing overwrite and write-error rules apply per input.
- `--output` remains single-input only.

### Per-input conversion

For each input in argument order, run the same pipeline as single-input `convert`:

```text
resolve output path
→ validate .mmp extension and input/output path conflict
→ check output existence unless --overwrite
→ parse with mod.ParseFile
→ plan with sequencer.Build
→ collect export diagnostics
→ apply --strict promotion
→ print diagnostics to stderr
→ write XML and WAV files with lmms.Export
→ print human summary or JSON object
```

Per-input failures use existing behavior and diagnostics:

- missing/unreadable input → exit code `3`;
- parse/sequencing or strict-promoted warning → exit code `4` (or `7` for safety-limit codes);
- export/write/overwrite failure → exit code `5`;
- directory input is handled as a pre-conversion usage error (`2`).

On a per-input failure, print that input's diagnostics/error to stderr, emit no summary or JSON object for that input, do not modify its output, and continue with the remaining inputs.

### Human output

For each successful input, print the same four-line block as single-input convert, in input order, without extra per-file prefixes or aggregate totals:

```text
convert: wrote <output> (<bytes> bytes, schema 1.2)
instruments: <N> external -> <sample dir>
instrument tracks: <N>
sample variants: <N> (limit 64)
```

A failed input emits no block. Single-input output is byte-for-byte unchanged.

### JSON output

With `--json`, emit one JSON object per successful input, in input order, one compact line per object, using the unchanged `006` object shape:

```json
{"ok":true,"output":"/path/one.mmp","schema":"1.2","bytes":1234,"warnings":["W_..."]}
```

Failed inputs emit no JSON object; their diagnostics remain on stderr. Single-input JSON output is unchanged.

### Exit status for multiple inputs

- All inputs succeed: exit `0`.
- At least one input fails: process all inputs, then exit with the code of the first failed input in argument order (for example, `3`, `4`, `5`, or `7`).
- Usage errors (`2`) abort before processing any input.

### Limitations

- Directory scanning, recursive traversal, `--outdir` output-directory mode, parallel jobs, watch mode, and dry-run are out of scope.
- A literal wildcard string that was not expanded by the shell is treated as an ordinary input path and fails as missing/unreadable (`3`).
- Duplicate input paths are processed in argument order; the second write follows the normal overwrite and WAV overwrite rules.

## Acceptance

Unit/integration tests:

- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsDefaultOutputs`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsMixedLayouts`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsHumanSummaryOrder`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsSampleDir`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsJSONLines`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsOutputFlagRejected`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsDirectoryRejected`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsContinueAfterFailure`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsFirstFailureExitCode`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsOverwritePerFile`
- `mmpzify/internal/cli/multi_convert_test.go::TestSingleInputUnchanged`

Fixtures:

- Uses existing `testdata/mod/one_sample.mod` (31-sample) and the `013` 15-sample fixture copied under distinct stems in temporary directories; no new committed fixture is required.

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/one_sample.mod testdata/mod/offsets.mod --overwrite
# both one_sample/one_sample.mmp (with one_sample_S*.wav) and offsets/offsets.mmp (with offsets_S*.wav) are written
./bin/mmpzify convert ~/mod/*.mod --overwrite
# shell-expanded list creates one folder per MOD beside it (`<stem>/<stem>.mmp` plus WAVs)
```

## Out of scope

- Directory input handling, recursive discovery, `--outdir`, `--jobs`/concurrency, fail-fast, dry-run, and watch mode.
- Changing single-input flag defaults or summary/JSON shapes.
- Non-MOD formats and schema 1.3/.mmpz/embedded output.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 014.1 Accept one or more `convert` inputs — remove the single-input rejection, update `--help`, add the `--output` multi-input usage error and directory pre-check, keep single-input behavior; parser tests pass.
- [x] 014.2 Convert each input independently — per-input default outputs/sample directories, shared flags including `--sample-dir`, repeated human summaries and JSON lines; integration tests pass.
- [x] 014.3 Continue after per-input failures and select the exit code — diagnostics per input, no writes for failed inputs, first-failure exit code; mixed-result tests pass.
- [x] 014.4 Update `README.md` and `README-PT.md` for multi-file `convert` — glob example, per-input defaults, `--output` single-input rule, and matching limitations.
