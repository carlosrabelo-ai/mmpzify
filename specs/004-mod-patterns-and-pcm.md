# 004 — MOD patterns and PCM

- Status: `done`
- Depends on: `003`

## Goal

A user can run `mmpzify inspect <file.mod>` and see the pattern count and a SHA-256 hash of every sample's PCM; the structural MOD IR is complete.

## Invariants

From [000-constitution.md](000-constitution.md):

- Patterns are row-major, 64 rows, `channels * 4` bytes per row.
- Sample PCM is signed 8-bit for MOD; `PCM` stores raw bytes and `BitDepth=8`.
- Pattern and sample reads are bounds-checked.
- The parser never mutates the input buffer.
- All limits from the constitution apply.

Local invariants:

- `len(pattern.Cells) == 64 * channels` for every pattern.
- `len(sample.PCM) == sample.Length` (declared length, zero-padded when truncated).
- Loop ranges are clamped before reaching the exporter.
- `Project.Patterns` length equals the computed `pattern_count`.
- `inspect` output from `003` is extended, not replaced by a second command.

## Behavior

### Pattern count

Pattern data starts at `0x043C`. Pattern count is computed from the raw 128-byte order table at `0x03B8..0x0437`:

```text
patternCountAll    = max({ordersRaw[i] | 0 <= i < 128 and ordersRaw[i] < 128}) + 1
patternCountPlayed = max({ordersRaw[i] | 0 <= i < SongLength and ordersRaw[i] < 128}) + 1
```

If the set is empty, the corresponding count is `0`.

Rules:

1. `0xFE`, `0xFF`, and every value `>= 128` are ignored for both counts.
2. `patternCountAll == 0` or `> 128` fails with `E_BAD_ORDER`.
3. `patternSize = 64 * channels * 4`.
4. `available = max(0, len(data) - 0x043C)`.
5. If `patternCountAll * patternSize <= available`, use `patternCountAll`.
6. Otherwise emit `W_PATTERN_COUNT_FALLBACK` and use `patternCountPlayed`:
   - `patternCountPlayed == 0` or `> 128` fails with `E_BAD_ORDER`.
   - if `patternCountPlayed * patternSize > available`, fail with `E_TRUNCATED_PATTERNS`.
7. The chosen `patternCount` determines the sample data offset: `sampleDataOffset = 0x043C + patternCount * patternSize`.

`Project.Orders` remains the first `SongLength` raw order bytes including any `0xFE`/`0xFF` values; the order simulator in `005` interprets them.

### Pattern layout and cells

```text
patternDataOffset = 0x043C
patternSize       = 64 * channels * 4
cellOffset        = patternDataOffset + (pattern*64 + row)*channels*4 + channel*4
```

Each cell:

```text
b0 = cell[0]
b1 = cell[1]
b2 = cell[2]
b3 = cell[3]

sampleNumber = (b0 & 0xF0) | (b2 >> 4)
period       = ((b0 & 0x0F) << 8) | b1
effect       = b2 & 0x0F
param        = b3
```

- `sampleNumber > 31` emits `W_BAD_SAMPLE_INDEX` (context `ByteOffset` = cell offset, `Sample` = invalid number) and is treated as `0`.
- An empty cell has all four fields zero.
- `period` is kept raw; effect-specific clamping happens in `005`/`009`–`011`.
- Pattern cells are stored row-major: `Cells[row*channels + channel]`.

### Pattern IR

```go
pattern := tracker.Pattern{
    Rows:  64,
    Cells: make([]tracker.Cell, 64*channels),
}
pattern.Cells[row*channels+ch] = tracker.Cell{
    Note:       period,
    Instrument: sampleNumber,
    Effect:     effect,
    Param:      param,
}
```

`Project.Patterns` is allocated with length `patternCount`; pattern index `i` corresponds to MOD pattern `i`.

### Sample PCM

Samples start at `sampleDataOffset` and are stored sequentially for indices `1..31`:

```text
offset(i) = sampleDataOffset + sum(sample.Length for 1..i-1)
```

For each sample `i`:

- Copy up to `sample.Length` bytes starting at `offset(i)`.
- If the file ends early, zero-pad the remainder and emit `W_SAMPLE_TRUNCATED` (once per truncated sample). Under `--strict` this diagnostic is `E_TRUNCATED_SAMPLES` and parsing fails.
- Extra file bytes after the last sample emit `W_UNUSED_BYTES` once.
- `sample.PCM` stores exactly `sample.Length` bytes (signed 8-bit values).
- `sample.SHA256 = hex(sha256(sample.PCM))` over the stored bytes, including empty samples (SHA-256 of the empty byte slice).
- `sample.BitDepth = 8`, `sample.Channels = 1`.

### `inspect` output update

This spec extends the `inspect` output from `003`:

- Insert a `patterns: <patternCount>` line after the `orders:` line.
- Append ` sha256=<hex>` to every sample line.

```text
mmpzify inspect: song.mod
format: mod
title: <title>
magic: M.K. channels: 4
song_length: 1 restart: 0
orders: 0
patterns: 1
samples: 31
  S01 name="bass" length=512 volume=64 finetune=0 loop=0+512 sha256=<64 hex chars>
  S02 name="" length=0 volume=0 finetune=0 loop=0+0 sha256=e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
  ...
```

`--json` adds `"patterns":<patternCount>` to the object from `003`:

```json
{"ok":true,"format":"mod","title":"...","magic":"M.K.","channels":4,"song_length":1,"restart":0,"orders":[0],"patterns":1,"samples":31}
```

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `E_BAD_ORDER` | ERROR | pattern count is `0` or exceeds `128` |
| `W_PATTERN_COUNT_FALLBACK` | WARNING | `patternCountAll` patterns do not fit in the file; used `patternCountPlayed` |
| `E_TRUNCATED_PATTERNS` | ERROR | neither pattern count fits in the file |
| `W_BAD_SAMPLE_INDEX` | WARNING | cell sample number `> 31` |
| `W_SAMPLE_TRUNCATED` | WARNING | sample data ends early; remainder zero-padded |
| `E_TRUNCATED_SAMPLES` | ERROR | truncated sample under `--strict` |
| `W_UNUSED_BYTES` | WARNING | extra bytes after the last sample |

## Acceptance

Unit tests:

- `mmpzify/internal/mod/pattern_test.go::TestMaxPlusOne`
- `mmpzify/internal/mod/pattern_test.go::TestFallbackToPlayed`
- `mmpzify/internal/mod/pattern_test.go::TestBadOrderLimit`
- `mmpzify/internal/mod/pattern_test.go::TestCellDecode`
- `mmpzify/internal/mod/pattern_test.go::TestEmptyCell`
- `mmpzify/internal/mod/pattern_test.go::TestBadSampleIndexWarning`
- `mmpzify/internal/mod/sample_test.go::TestSequentialOffsets`
- `mmpzify/internal/mod/sample_test.go::TestTruncatedSampleZeroPads`
- `mmpzify/internal/mod/sample_test.go::TestTruncatedSampleStrict`
- `mmpzify/internal/mod/sample_test.go::TestLoopClamp`
- `mmpzify/internal/mod/sample_test.go::TestUnusedBytesWarning`
- `mmpzify/internal/mod/sample_test.go::TestSampleSHA256`
- `mmpzify/internal/mod/ir_test.go::TestPatternCellCount`
- `mmpzify/internal/mod/ir_test.go::TestSamplePCMSize`

Integration tests:

- `mmpzify/internal/cli/inspect_test.go::TestInspectOneSampleFixture` (updated output)
- `mmpzify/internal/cli/inspect_test.go::TestInspectJSON` (with `patterns`)
- `mmpzify/internal/cli/inspect_test.go::TestInspectTruncatedSampleWarning`
- `mmpzify/internal/cli/inspect_test.go::TestInspectTruncatedPatternsExitCode`

Fixtures:

- `testdata/mod/one_sample.mod` — one 512-byte sample, one pattern, one C-2 note.
- `testdata/mod/truncated_sample.mod` — claims more sample bytes than the file provides.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_PATTERN_COUNT_FALLBACK` | `TestFallbackToPlayed` |
| `E_TRUNCATED_PATTERNS` | `TestInspectTruncatedPatternsExitCode` |
| `E_BAD_ORDER` | `TestBadOrderLimit` |
| `W_BAD_SAMPLE_INDEX` | `TestBadSampleIndexWarning` |
| `W_SAMPLE_TRUNCATED`, `E_TRUNCATED_SAMPLES` | `TestTruncatedSampleZeroPads`, `TestTruncatedSampleStrict` |
| `W_UNUSED_BYTES` | `TestUnusedBytesWarning` |
| `W_LOOP_CLAMPED` | `TestLoopClamp` |

Human checkpoint:

```bash
make build
./bin/mmpzify inspect testdata/mod/one_sample.mod
```

## Out of scope

- Order simulation, note events, and tempo (`005`).
- Pitch/volume effect semantics (`009`, `010`, `011`).
- LMMS XML (`006`).
- 15-sample layout patterns and PCM (added by [`013`](013-15-sample-soundtracker.md)) and split layout variants (out of v1 scope).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 004.1 Implement pattern count and cell decoding — exact formulas, empty cells, bad sample index; pattern tests pass.
- [x] 004.2 Implement sample PCM extraction and loop validation — offsets, zero-padding, loop clamp, SHA-256; sample tests pass.
- [x] 004.3 Implement truncation and extra-byte diagnostics plus IR invariants — `W_SAMPLE_TRUNCATED`, `E_TRUNCATED_SAMPLES`, `W_UNUSED_BYTES`, cell/sample size checks; IR and truncation tests pass.
- [x] 004.4 Extend `inspect` with pattern count and sample hashes — human and JSON output updated; CLI inspect tests pass.
