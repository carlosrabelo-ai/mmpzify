# 013 — 15-sample SoundTracker MOD

- Status: `done`
- Depends on: `003`, `004`, `006`, `011`, `012`

## Goal

A user can run `inspect`, `plan`, and `convert` on 4-channel 15-sample SoundTracker MOD files that have no format magic, obtaining the same MOD IR and LMMS schema 1.2 project with external WAV samples as for 31-sample MOD files.

## Invariants

From [000-constitution.md](000-constitution.md):

- All MOD multi-byte fields are big-endian.
- MOD limits: 128 order entries, 64 rows per pattern, 32 channels, 64 MiB input.
- Sample PCM is signed 8-bit, mono, for MOD; downstream timing, pitch, effects, and export rules are unchanged.
- Output remains `.mmp` schema 1.2 with external 16-bit little-endian PCM WAV samples and absolute `src` paths.
- Deterministic XML, atomic output writes, stable diagnostic codes, and exit codes are unchanged.
- Existing 31-sample MOD behavior, outputs, and diagnostics remain unchanged.

Local invariants:

- 15-sample SoundTracker layout is 4 channels, 15 samples, no magic, and 64 rows per pattern.
- 15-sample header offsets: title `0x0000` (20 bytes), sample headers `0x0014` (15 × 30 bytes), song length `0x01D6`, restart `0x01D7`, order table `0x01D8` (128 bytes), pattern data `0x0258` (600).
- `Project.Format` remains `tracker.FormatMOD`.
- For a 15-sample project, `Project.Metadata["layout"] = "15-sample"` and `Project.Metadata["magic"] = ""`.
- For a 15-sample project, `Project.Samples` has length `16` with index `0` unused and indices `1..15` populated.
- Pattern cells with sample number `> 15` emit `W_BAD_SAMPLE_INDEX` at the cell offset and are treated as sample `0`.
- Pattern size is `64 * channels * 4` bytes (`1024` bytes for the default 4 channels).
- A valid 15-sample file is at least `600 + 1024 = 1624` bytes; the existing minimum length rule `len(data) < 1084` → `E_TOO_SHORT` is unchanged.

## Behavior

### Layout detection

`ParseBytes` applies the same empty-input, maximum-size, and minimum-length checks as `003` before layout detection. Inputs shorter than `1084` bytes still fail with `E_TOO_SHORT`.

When `len(data) >= 1084`:

1. Validate `Options.AssumeChannels` when nonzero exactly as in `003` (`1..32`, otherwise `E_BAD_CHANNELS` at offset `0`).
2. Read the four bytes at `0x0438` as the candidate 31-sample magic.
3. If those bytes are a supported 31-sample magic (`M.K.`, `M!K!`, `M&K!`, `N.T.`, `4CHN`, `FLT4`, `6CHN`, `8CHN`, `CD81`, `OKTA`, `OCTA`, `TDZ1`, `TDZ2`, `TDZ3`, or the `xCHN`/`xxCH`/`xxCN` families), use the 31-sample layout and the existing channel resolution.
4. If those bytes are `FLT8` and `Options.AssumeChannels` is zero, return `E_UNSUPPORTED_LAYOUT` with byte offset `0x0438` as before. With a nonzero `AssumeChannels`, preserve the existing 31-sample override behavior.
5. If `Options.AssumeChannels` is nonzero and the magic is not a supported 31-sample magic, use the 15-sample layout only when the 15-sample structural check below succeeds; otherwise use the existing 31-sample override behavior.
6. If `Options.AssumeChannels` is zero and the magic is not a supported 31-sample magic, use the 15-sample layout when the structural check below succeeds; otherwise preserve the existing 31-sample magic diagnostics (`E_UNSUPPORTED_LAYOUT` for non-printable magic, `E_BAD_MAGIC` for printable unknown magic, at offset `0x0438`).

15-sample structural check (`detects15Sample`):

```text
songLength     = data[0x01D6]
rawOrders      = data[0x01D8 : 0x01D8+128]
allPatterns    = patternCount(rawOrders)
playedPatterns = patternCount(rawOrders[:songLength])
```

The structural check succeeds when:

- `songLength` is in `1..128`;
- `allPatterns` is in `1..128` and `600 + allPatterns * 4 * 64 * 4 <= len(data)`;
- or `playedPatterns` is in `1..128` and `600 + playedPatterns * 4 * 64 * 4 <= len(data)`.

Sample PCM length is not part of the structural check; declared sample lengths are validated later by the PCM extractor so truncated 15-sample files still receive `W_SAMPLE_TRUNCATED`/`E_TRUNCATED_SAMPLES` as for 31-sample files. A candidate with an invalid `songLength` is not treated as 15-sample and falls through to the existing 31-sample magic diagnostics.

Here `patternCount` follows `004`: values `>= 128` are ignored and the result is the highest valid order plus one (`0` when none).

When the 15-sample layout is selected:

- Its fixed channel count is `4`.
- If `Options.AssumeChannels > 0`, `Project.Channels` becomes that value and pattern cell width uses it; structural detection always uses the canonical 4-channel layout.
- `Project.Metadata["layout"] = "15-sample"` and `Project.Metadata["magic"] = ""`.

### 15-sample header and sample headers

For the selected 15-sample layout:

| Offset | Size | Field | Type |
| ---: | ---: | --- | --- |
| `0x0000` | 20 | `Title` | bytes |
| `0x0014` | 450 | 15 sample headers, 30 bytes each | bytes |
| `0x01D6` | 1 | `SongLength` | uint8 |
| `0x01D7` | 1 | `Restart` | uint8 |
| `0x01D8` | 128 | order table | uint8[128] |
| `0x0258` | variable | pattern data | bytes |

Rules:

- `Title = textcodec.Decode(data[0:20])`.
- `SongLength = int(data[0x01D6])`; values outside `1..128` fail with `E_BAD_SONG_LENGTH` at byte offset `0x01D6`.
- `Restart = int(data[0x01D7])`.
- `Orders` is a copy of `data[0x01D8 : 0x01D8+SongLength]`.
- Parse exactly 15 sample headers at `0x0014 + 30*i` for `i = 0..14`, using the same field layout, text decoding, signed finetune nibble, volume clamp (`W_VOLUME_CLAMPED` at header+`0x19`), and loop clamp rules (`W_LOOP_CLAMPED` at header+`0x1A`/`0x1C`) from `003`. Sample indices are `1..15`.
- `Project.Samples = make([]tracker.Sample, 16)`; index `0` stays zero-valued.

### 15-sample pattern count and patterns

Pattern count follows the `004` rules with:

- order table at `0x01D8`;
- `patternDataOffset = 0x0258`;
- `channels = Project.Channels`;
- `patternSize = 64 * channels * 4`;
- `available = max(0, len(data) - 0x0258)`.

Diagnostic byte offsets for this layout:

- `E_BAD_ORDER` at `0x01D8`;
- `W_PATTERN_COUNT_FALLBACK` at `0x0258`;
- `E_TRUNCATED_PATTERNS` at `0x0258`.

Pattern cells are decoded row-major from `0x0258 + (pattern*64 + row)*channels*4 + channel*4` with the same four-byte cell encoding from `004`, except that the valid sample-number ceiling is `15`:

- `sampleNumber > 15` emits `W_BAD_SAMPLE_INDEX` at the cell byte offset with `Context.Sample = sampleNumber` and is stored as `0`.
- A sample number of `0` is unchanged.

### 15-sample sample PCM

Sample PCM starts at:

```text
sampleDataOffset = 0x0258 + patternCount * 64 * channels * 4
```

Samples `1..15` are read sequentially in index order with the same rules as `004`:

- copy up to `Sample.Length` bytes; zero-pad incomplete data and emit `W_SAMPLE_TRUNCATED` once per truncated sample;
- under `--strict`, truncated data emits `E_TRUNCATED_SAMPLES` and parsing fails;
- `PCM` stores exactly `Sample.Length` bytes, `SHA256` hashes the stored bytes (including empty samples);
- bytes after sample 15 emit `W_UNUSED_BYTES` once at the first extra byte offset;
- `BitDepth = 8`, `Channels = 1`, `Rate = 8287`.

### CLI behavior

`inspect`:

- Human output keeps `format: mod`.
- When `Metadata["magic"] == ""`, the header line prints `magic: (none) channels: <N>`.
- `samples: 15` and the sample list contain `S01..S15` only.
- JSON keeps the `006`/`003` field names and order; `magic` is `""` and `samples` is `15`.

`plan` and `convert`:

- Use the same `005` sequencing and `006`–`011` export pipeline with `Project.Channels`, `Project.Samples[1..15]`, and decoded patterns.
- `convert` writes schema 1.2 `.mmp` output, external WAV files named `<SourceName>_S%02d.wav` for samples `1..15`, instrument tracks, automation, and diagnostics exactly as for 31-sample input.

### Diagnostics

| Code | Severity | Condition in 15-sample layout |
| --- | --- | --- |
| `E_TOO_SHORT` | ERROR | input shorter than `1084` bytes |
| `E_BAD_CHANNELS` | ERROR | `--assume-channels` outside `1..32` |
| `E_BAD_SONG_LENGTH` | ERROR | 31-sample layout only; a 15-sample candidate with invalid `SongLength` falls through to magic diagnostics |
| `E_BAD_ORDER` | ERROR | computed pattern count `0` or `> 128`; offset `0x01D8` |
| `W_PATTERN_COUNT_FALLBACK` | WARNING | fallback to played pattern count; offset `0x0258` |
| `E_TRUNCATED_PATTERNS` | ERROR | pattern data does not fit; offset `0x0258` |
| `W_BAD_SAMPLE_INDEX` | WARNING | cell sample number `> 15`; offset is cell offset |
| `W_SAMPLE_TRUNCATED` / `E_TRUNCATED_SAMPLES` | WARNING / ERROR | sample PCM ends early |
| `W_UNUSED_BYTES` | WARNING | extra bytes after sample 15 |
| `W_VOLUME_CLAMPED` | WARNING | sample volume `> 64` |
| `W_LOOP_CLAMPED` | WARNING | sample loop outside sample length |

If 15-sample structural detection fails, existing 31-sample magic diagnostics (`E_UNSUPPORTED_LAYOUT` / `E_BAD_MAGIC`) remain in effect; no new detection diagnostic code is introduced.

## Acceptance

Unit tests:

- `mmpzify/internal/mod/layout15_test.go::TestDetect15Sample`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleHeaderOffsets`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleSampleHeaders`
- `mmpzify/internal/mod/layout15_test.go::Test15SamplePatternCount`
- `mmpzify/internal/mod/layout15_test.go::Test15SamplePatternsAndPCM`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleTruncatedAndUnused`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleBadSampleIndex`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleStrictPromotion`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleAssumeChannels`
- `mmpzify/internal/mod/layout15_test.go::Test15SampleDetectionDoesNotBreak31Sample`
- `mmpzify/internal/cli/fifteen_sample_test.go::TestInspect15Sample`
- `mmpzify/internal/cli/fifteen_sample_test.go::TestInspect15SampleJSON`
- `mmpzify/internal/cli/fifteen_sample_test.go::TestPlan15Sample`
- `mmpzify/internal/cli/fifteen_sample_test.go::TestConvert15Sample`
- `mmpzify/internal/cli/fifteen_sample_test.go::TestConvert15SampleWAVs`

Fixture:

- `testdata/mod/fifteen_sample.mod` — 4-channel 15-sample SoundTracker MOD without magic, at least one pattern, non-empty sample data, sample loop, and at least one note/effect, used by `mod` and CLI tests.

Human checkpoint:

```bash
make build
./bin/mmpzify inspect testdata/mod/fifteen_sample.mod
./bin/mmpzify plan testdata/mod/fifteen_sample.mod
./bin/mmpzify convert testdata/mod/fifteen_sample.mod --output build/fifteen.mmp
# open build/fifteen.mmp in LMMS and press play to hear the converted samples
```

## Out of scope

- `FLT8` split layouts (`E_UNSUPPORTED_LAYOUT`).
- 15-sample layouts with channel counts other than 4 in the file format itself; `--assume-channels` remains a CLI override only.
- 15-sample effect semantics different from ProTracker effects; effects reuse `005` and `009`–`011`.
- MED/OctaMED, DigiBooster, Sonic Arranger, XM, S3M, IT, synth/chip formats, schema 1.3, `.mmpz`, embedded samples, and directory batch conversion (positional multi-file conversion is added by `014`).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 013.1 Implement 15-sample layout detection and parser — layout constants, structural detection, 15-sample header/order/sample headers, patterns, PCM extraction, metadata, and `mod` tests pass.
- [x] 013.2 Support 15-sample layout in `inspect`, `plan`, and `convert` — `magic: (none)`/empty JSON, `samples: 15`, end-to-end fixture conversion with WAVs; CLI tests pass.
- [x] 013.3 Harden 15-sample diagnostics and strict/assume behavior — malformed headers, truncation, unused bytes, bad sample index, and `--assume-channels` covered by tests.
- [x] 013.4 Update `README.md` and `README-PT.md` for 15-sample SoundTracker support — supported inputs/limitations reflect the new layout with matching sections and commands.
