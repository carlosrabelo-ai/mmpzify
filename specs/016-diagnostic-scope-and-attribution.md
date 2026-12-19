# 016 — Diagnostic scope and attribution

- Status: `implementing`
- Depends on: `004`, `013`, `014`, `015`

## Goal

Multi-file conversion reports every per-input diagnostic with its input path, and pattern-cell diagnostics are emitted only for patterns reachable from the song's played orders.

## Invariants

From [000-constitution.md](000-constitution.md):

- Stable diagnostic codes, severities, messages, strict promotion, and exit codes are unchanged.
- Physical parsing, sample extraction, layout offsets, and generated `.mmp`/WAV output are unchanged.
- Single-input behavior and stderr bytes remain unchanged.
- Every input in a multi-file conversion is still processed independently in argument order.
- `--json` stdout shapes and human stdout blocks are unchanged.

Local invariants:

- Pattern reachability is computed only from `Project.Orders[0:SongLength]`; raw order-table entries beyond `SongLength` never make a pattern reachable.
- Entries `0xFE`, `0xFF`, and values outside the pattern range do not add patterns to the reachable set.
- All physical patterns remain stored in `Project.Patterns` with their decoded cells and with the same pattern count/sample-data offset as before.
- Only cell-level diagnostics are suppressed for unreachable patterns; structural/truncation errors and header/sample diagnostics are always emitted.
- In multi-file `convert` (two or more positional inputs), every per-input stderr line starts with `mmpzify: <input>: `; usage errors detected before per-input conversion keep the existing unprefixed `mmpzify: <message>` form.
- In single-input `convert`, stderr lines are byte-for-byte identical to the pre-`016` behavior.

## Behavior

### Pattern reachability

Given a parsed project with `SongLength` and `Orders`:

```text
reachable = {}
for i in 0..SongLength-1:
    if Orders[i] >= 0 and Orders[i] < len(Project.Patterns):
        reachable.add(Orders[i])
```

- For MOD 31-sample and 15-sample projects, `len(Project.Patterns)` is the computed physical pattern count.
- For S3M projects, `len(Project.Patterns)` is `patternPtrCount`.
- A pattern index is reachable when it appears in `reachable`, regardless of whether execution reaches that order before a jump or loop.

Cell-level diagnostics are emitted only while decoding pattern `p` when `p` is in `reachable`.

| Diagnostic | Scope |
| --- | --- |
| `W_BAD_SAMPLE_INDEX` (MOD/15-sample) | suppressed for unreachable patterns |
| `W_S3M_INSTRUMENT_OOB` | suppressed for unreachable patterns |
| `W_BAD_S3M_NOTE` | suppressed for unreachable patterns |
| `W_VOLUME_CLAMPED` with pattern/row/channel cell context | suppressed for unreachable patterns |
| `W_EFFECT_UNSUPPORTED` with pattern-cell context | suppressed for unreachable patterns |
| `W_UNSUPPORTED_S3M_CHANNEL` | channel/header-level: always emitted |
| `W_VOLUME_CLAMPED` / `W_LOOP_CLAMPED` on sample headers | sample/header-level: always emitted |
| `W_SAMPLE_TRUNCATED` / `E_TRUNCATED_SAMPLES` | sample data-level: always emitted |
| `E_BAD_S3M_PATTERN`, `E_TRUNCATED_S3M`, `E_TRUNCATED_PATTERNS`, `E_BAD_ORDER`, `E_UNSUPPORTED_S3M_SAMPLE` | structural/value errors: always emitted |

- Unreachable patterns are still unpacked into `Project.Patterns`; their cells have the same values as before. Suppressing diagnostics does not remove or zero the cells.
- Sample-data offsets, SHA-256 hashes, generated plans, and `.mmp`/WAV files are unchanged for inputs whose only changes are suppressed unreachable-pattern diagnostics.
- Under `--strict`, unreachable-pattern warnings that are no longer emitted cannot cause strict failure; warnings from reachable patterns and all non-cell warnings still promote normally.

Corpus effect:

- A module like `axl_f.mod` with `song_length=7` and reachable patterns `0..6` no longer emits `W_BAD_SAMPLE_INDEX` for physical patterns `7..62` (which are not played by the song), while warnings for invalid cells inside patterns `0..6` remain.
- `W_BAD_SAMPLE_INDEX` warnings in played patterns (for example invalid cells in reachable patterns of `dmtrip.mod`) remain unchanged.

### Multi-file diagnostic attribution

When `convert` has two or more positional inputs:

- Every diagnostic line emitted for an input becomes:

```text
mmpzify: <input>: <CODE>: <message>
```

where `<input>` is the input argument string exactly as supplied on the command line. Example:

```text
mmpzify: /home/carlos/mod/djdancer.mod: E_BAD_MAGIC: unknown MOD magic "ents"
mmpzify: /home/carlos/mod/axl_f.mod: W_SAMPLE_TRUNCATED: sample 3 data ends early
```

- Every non-diagnostic per-input failure line becomes:

```text
mmpzify: <input>: <error text>
```

where `<error text>` is the existing error text for that input. Example for a missing input:

```text
mmpzify: /home/carlos/mod/missing.mod: open /home/carlos/mod/missing.mod: no such file or directory
```

- Strict-promoted diagnostics use the same `mmpzify: <input>: <CODE>: <message>` form.
- The relative order of diagnostics for an input is unchanged; interleaving with other inputs follows input argument order.
- Human success output, JSON output, output paths, WAV paths, exit-code selection, and continue-after-failure behavior are unchanged.
- The `--output requires a single input` usage error, directory-input pre-check usage error, unknown flags, invalid flag values, and missing-flag-value errors stay unprefixed and exit `2` before any per-input conversion.

Single-input exceptions:

- With exactly one positional input, diagnostics remain `mmpzify: <CODE>: <message>` and non-diagnostic failures remain `mmpzify: <error text>` with no input prefix.
- `inspect` and `plan` remain single-input commands with their existing stderr format.

## Acceptance

Unit tests:

- `mmpzify/internal/mod/pattern_test.go::TestUnreachablePatternDiagnosticsSuppressed`
- `mmpzify/internal/mod/pattern_test.go::TestPlayedPatternBadSampleStillWarns`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleUnreachablePatternDiagnosticsSuppressed`
- `mmpzify/internal/s3m/pattern_test.go::TestS3MUnreachablePatternDiagnosticsSuppressed`
- `mmpzify/internal/s3m/pattern_test.go::TestS3MReachablePatternStillWarns`

Integration tests:

- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsDiagnosticsPrefixed`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsReadErrorPrefixed`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsUsageErrorsUnprefixed`
- `mmpzify/internal/cli/multi_convert_test.go::TestSingleInputDiagnosticsUnchanged`
- `mmpzify/internal/cli/multi_convert_test.go::TestMultipleInputsJSONStdoutUnchanged`

Fixtures:

- `testdata/mod/unreachable_pattern.mod` — 31-sample MOD with `SongLength=1`, order `[0]`, and at least two physical patterns where the played pattern is valid and an unreachable pattern contains cells with invalid sample indices; parsing emits no `W_BAD_SAMPLE_INDEX`.
- S3M reachability tests reuse `testdata/s3m/one_sample.s3m` or build an in-memory S3M with an extra unreferenced pattern containing cell warnings.
- Multi-file CLI tests reuse existing MOD fixtures and temporary copies/stems.

Human checkpoint:

```bash
make build
./bin/mmpzify inspect testdata/mod/unreachable_pattern.mod 2>stderr.txt
# stderr.txt has no W_BAD_SAMPLE_INDEX from the unreferenced pattern
./bin/mmpzify convert ~/mod/always.mod ~/mod/djdancer.mod --overwrite
# stderr lines start with: mmpzify: <input path>: ...
```

## Out of scope

- Deduplicating, counting, or suppressing repeated warning lines for reachable patterns (`boingbum.mod` E0x repeats) — every remaining emitted diagnostic stays one line.
- Dropping or zeroing unreachable patterns from `Project.Patterns` or skipping their physical bytes.
- Changing reachability based on dynamic jumps/loops or skipping unreachable sample extraction.
- Adding input-path prefixes to `inspect`, `plan`, or single-input `convert`.
- Changing diagnostic codes, severities, messages, or JSON `warnings` arrays.
- Directory scanning, output-directory batch mode, or concurrency.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 016.1 Suppress cell-level diagnostics for unreachable patterns — compute the played-pattern set from `Orders[0:SongLength]`, keep physical decoding/output unchanged, cover MOD/15-sample/S3M reachable vs unreachable warnings and the `unreachable_pattern.mod` fixture; unit tests pass.
- [ ] 016.2 Prefix per-input stderr lines with the input path in multi-file convert — apply `mmpzify: <input>: ` to diagnostics and per-input errors only for two or more inputs, keep usage errors and single-input stderr unchanged, and cover JSON/stdout isolation; CLI tests pass.
