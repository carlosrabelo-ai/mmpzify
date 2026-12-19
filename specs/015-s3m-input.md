# 015 — ScreamTracker III (S3M) input

- Status: `implementing`
- Depends on: `006`, `008`, `010`, `011`, `012`, `014`

## Goal

A user can run `inspect`, `plan`, and `convert` on ScreamTracker III (S3M) modules — including misnamed files such as `djdancer.mod` — obtaining the common tracker IR, LMMS schema 1.2 project, and external WAV sample files.

## Invariants

From [000-constitution.md](000-constitution.md):

- Output remains `.mmp` schema 1.2 with external 16-bit little-endian PCM WAV samples and absolute `src` paths.
- Per-file conversion, deterministic XML, atomic output writes, stable diagnostic codes, strict promotion, and exit codes match `006`–`014`.
- All parsing populates `internal/tracker` types; `lmms` never parses tracker modules.
- Inputs larger than 64 MiB fail with `E_INPUT_TOO_LARGE`.
- A 32-channel ceiling applies to S3M inputs.

Local invariants:

- `Project.Format` is `tracker.FormatS3M` (`"s3m"`).
- All S3M integer fields are little-endian.
- S3M detection is by content, not extension: header bytes `0x1C=0x1A`, `0x1D=0x10`, and signature `"SCRM"` at `0x2C`.
- `internal/s3m` exposes `Detect`, `ParseFile`, and `ParseBytes`; `ParseFile` computes the file SHA-256, sets `SourcePath`, and delegates to `ParseBytes`.
- `Project.Channels` is the count of active PCM channels selected by `channelSettings`; compact channel indices preserve ascending original channel order.
- `Project.Samples` has length `instrumentCount + 1`; index `0` is unused.
- S3M sample PCM is converted to signed 8-bit mono bytes in `tracker.Sample.PCM` before hashing and export.
- `tracker.Cell` has the optional `Volume`/`VolumeSet` fields; MOD decoders always leave `VolumeSet=false`.
- The initial S3M channel-pan lookup is not applied; channels start centered. Explicit S3M pan effects are mapped.
- Unsupported S3M features fail or warn before any output file is written; strict promotion applies to S3M warnings.
- The exhaustive S3M features listed in `Out of scope` are not silently guessed.

## Behavior

### Package API

```go
package s3m

type Options struct {
    Strict      bool
    MaxFileSize int64 // 0 means 64 MiB
}

func Detect(data []byte) bool
func ParseFile(path string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
func ParseBytes(data []byte, source string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
```

- `Detect(data)` returns true when `len(data) >= 0x30` and `data[0x2C:0x30] == "SCRM"`.
- `ParseBytes` validates the size limit, header signature bytes, fields, and table bounds.
- `ParseFile` applies the same empty/missing/read and size behavior as `mod.ParseFile`.
- `ParseBytes` sets `SourcePath = source` and leaves `SourceSHA256` empty.
- `Options.Strict` promotes every warning produced by parsing S3M data to an error; the returned `error` is non-nil and the caller exits `4`.

### Format dispatch precedence

The CLI selects a parser from the loaded bytes in this order:

1. If `len(data) >= 1084` and the four bytes at `0x0438` are a supported 31-sample MOD magic, or `FLT8`, use the MOD parser and its existing behavior.
2. Otherwise, if `s3m.Detect(data)` is true, use `s3m.ParseBytes`.
3. Otherwise, use the existing MOD parser, preserving 15-sample structural detection and existing magic diagnostics.

A file whose name ends in `.mod` but whose content is S3M is parsed as S3M. `--assume-channels` is ignored for S3M input; the channel count always comes from `channelSettings`.

### S3M header layout

The fixed header occupies `0x00..0x5F`:

| Offset | Size | Field | Meaning |
| ---: | ---: | --- | --- |
| `0x0000` | 28 | `Title` | NUL-padded text |
| `0x001C` | 1 | `sig1` | must be `0x1A` |
| `0x001D` | 1 | `type` | must be `0x10` |
| `0x001E` | 2 | reserved | ignored |
| `0x0020` | 2 | `orderCount` | uint16 LE, `1..1024` |
| `0x0022` | 2 | `instrumentCount` | uint16 LE, `0..255` |
| `0x0024` | 2 | `patternPtrCount` | uint16 LE, `1..1024` |
| `0x0026` | 2 | `flags` | bit 7 marks `ptrSpecial` valid; other bits ignored |
| `0x0028` | 2 | `trackerVersion` | uint16 LE |
| `0x002A` | 2 | `sampleType` | `1` signed PCM; `2` unsigned PCM |
| `0x002C` | 4 | `sig2` | `"SCRM"` |
| `0x0030` | 1 | `globalVolume` | stored in metadata |
| `0x0031` | 1 | `initialSpeed` | default speed; `0` becomes `6` |
| `0x0032` | 1 | `initialTempo` | default BPM; `0` becomes `125` |
| `0x0033` | 1 | `masterVolume` | ignored |
| `0x0034` | 1 | `ultraClickRemoval` | ignored |
| `0x0035` | 1 | `defaultPan` | ignored |
| `0x0036` | 8 | reserved | ignored |
| `0x003E` | 2 | `ptrSpecial` | ignored |
| `0x0040` | 32 | `channelSettings` | one byte per of 32 channels |
| `0x0060` | variable | order list, instrument parapointers, pattern parapointers | see below |

Validation:

- If `len(data) < 0x60` after S3M signature detection, emit `E_TRUNCATED_S3M` at byte offset `len(data)`.
- `sig1 != 0x1A`, `type != 0x10`, `sampleType` not in `{1, 2}`, `orderCount == 0`, `orderCount > 1024`, `instrumentCount > 255`, `patternPtrCount == 0`, or `patternPtrCount > 1024` fail with `E_BAD_S3M_HEADER` at the field offset.
- `0x60 + orderCount + 2*(instrumentCount + patternPtrCount)` must be at most `len(data)`; otherwise fail with `E_TRUNCATED_S3M` at the byte offset where the table overruns.
- A `0xFF` entry in the order list terminates the song: `SongLength` is the index of the first `0xFF`; if none, `SongLength = orderCount`. `SongLength == 0` fails with `E_BAD_S3M_HEADER` at `0x60`.
- `Project.Orders` is a copy of the first `SongLength` order bytes; `0xFE` skip markers are preserved and `0xFF` is not included.
- `Project.Restart = 0`.
- `Project.Title = textcodec.Decode(data[0x00:0x1C])`.

Channel selection from `channelSettings` (offset `0x40 + i` for `i = 0..31`):

- Values `0..15` are active PCM channels.
- Values `16..127` are unsupported Adlib channels: ignore them and emit `W_UNSUPPORTED_S3M_CHANNEL` once per channel at the setting's byte offset.
- Values `128..254` are disabled and `255` is unused: ignore silently.
- Active channels are compacted in ascending original channel index order. Original channel `i` maps to compact index equal to its rank among active channels. `Project.Channels` is the count of active PCM channels.
- If there are no active PCM channels, fail with `E_BAD_S3M_HEADER` at offset `0x40`.

`Project.Metadata` stores at least:

| Key | Value |
| --- | --- |
| `tracker_version` | `fmt.Sprintf("%04X", trackerVersion)` |
| `initial_speed` | decimal `initialSpeed` |
| `initial_tempo` | decimal `initialTempo` |
| `global_volume` | decimal `globalVolume` |
| `sample_type` | decimal `sampleType` |
| `speed` | decimal speed after the `0 -> 6` default |
| `tempo` | decimal tempo after the `0 -> 125` default |

`buildTempo` therefore starts from the S3M initial speed and tempo through the existing `speed`/`tempo` metadata keys.

### Instrument and sample extraction

Instrument and pattern parapointers are little-endian uint16 values in units of 16 bytes; the byte offset is `value * 16`. A parapointer value `0` means absent/empty.

Instrument parapointers start at:

```text
instrumentPointerOffset = 0x60 + orderCount
```

Pattern parapointers start at:

```text
patternPointerOffset = instrumentPointerOffset + 2*instrumentCount
```

Each instrument `i` in `1..instrumentCount` uses its header at `instrumentPointerOffset`'s pointer:

| Offset from header | Size | Field | Meaning |
| ---: | ---: | --- | --- |
| `0x00` | 1 | type | `0` empty; `1` PCM; `2..7` OPL/Adlib |
| `0x01` | 12 | filename | DOS name; used only as fallback name |
| `0x0D` | 1 | ptrDataH | upper byte of sample parapointer |
| `0x0E` | 2 | ptrDataL | uint16 LE lower 16 bits of sample parapointer |
| `0x10` | 4 | length | uint32 LE; effective bytes = `length & 0xFFFF` |
| `0x14` | 4 | loopStart | uint32 LE bytes |
| `0x18` | 4 | loopEnd | uint32 LE bytes |
| `0x1C` | 1 | volume | `0..64`; clamp above `64` with `W_VOLUME_CLAMPED` |
| `0x1D` | 1 | reserved | ignored |
| `0x1E` | 1 | pack | must be `0` (unpacked) |
| `0x1F` | 1 | flags | bit 0 loop, bit 1 stereo, bit 2 16-bit; bits 1 and 2 unsupported |
| `0x20` | 4 | c2spd | uint32 LE; `0` becomes `8363` |
| `0x24` | 12 | internal | ignored |
| `0x30` | 28 | title | NUL-padded CP437/ASCII sample name |

Rules:

- Header bounds: pointer `p` must satisfy `p + 0x50 <= len(data)`, otherwise `E_TRUNCATED_S3M` at `p`.
- Type `0`: store an empty `tracker.Sample` at index `i` (no warning).
- Types `2..7`: emit `W_UNSUPPORTED_S3M_INSTRUMENT` at `p`, skip the instrument, and store an empty sample at index `i`.
- Any other type fails with `E_BAD_S3M_HEADER` at `p`.
- For type `1`: `pack != 0`, `flags&0x02 != 0`, or `flags&0x04 != 0` fails with `E_UNSUPPORTED_S3M_SAMPLE` at `p + 0x1E` (or `p + 0x1F` for flags).
- Sample data offset is `((ptrDataH << 16) | ptrDataL) * 16`.
- `Sample.Index = i`.
- `Sample.Name = textcodec.Decode(title)`; if the decoded title is empty, use `textcodec.Decode(filename)`.
- `Sample.Length = effective length` (0..65535).
- If the sample range `[dataOffset, dataOffset+length)` extends beyond `len(data)`, copy the available bytes, zero-pad the rest to `length`, emit `W_SAMPLE_TRUNCATED` once at the available end, and keep `Sample.Length` at the declared length. Under `Strict`, emit `E_TRUNCATED_SAMPLES` and fail parsing.
- `Sample.BitDepth = 8`, `Sample.Channels = 1`, `Sample.Pan = 0`, `Sample.Finetune = 0`, `Sample.Rate = int(c2spd)` (after the zero default).
- Signedness conversion: when header `sampleType == 2`, convert each PCM byte to the signed representation by XOR with `0x80`; when `sampleType == 1`, copy signed bytes unchanged. `Sample.PCM` therefore contains signed 8-bit values consistent with MOD samples and `wav.Encode`.
- Loop handling: if `flags&0x01 != 0` and `loopEnd > loopStart`:
  - `loopEnabled = true`;
  - if `loopStart >= length`, disable the loop, set `loopStart = 0`, `loopLength = 0`, emit `W_LOOP_CLAMPED`;
  - otherwise clamp `loopEnd` to `length`; if clamped, emit `W_LOOP_CLAMPED`;
  - `Sample.LoopStart = loopStart`, `Sample.LoopLength = loopEnd - loopStart`.
- If loop flag is clear or `loopEnd <= loopStart`: `LoopEnabled=false`, `LoopStart=0`, `LoopLength=0`.
- `Sample.Volume` is the clamped instrument volume; `Sample.SHA256` is the hex SHA-256 of stored `Sample.PCM` (including empty hash for zero-length samples).

### Sample defaults

The S3M sample volume byte from the instrument header is stored in `Sample.Volume` and remains the sample default; cell volumes and `Cxx`-style volume events are independent `tracker.EventSetVolume` events.

### Packed pattern layout

For each pattern `p` in `0..patternPtrCount-1`, its parapointer is at `patternPointerOffset + 2*p`:

- Pointer `0` produces an empty pattern: `Rows = 64`, all cells zero, no diagnostic.
- Pointer `q` must satisfy `q + 2 <= len(data)`; the uint16 LE at `q` is `packedLen`, and must satisfy `packedLen >= 2` and `q + packedLen <= len(data)`. Violations emit `E_TRUNCATED_S3M` at `q`.
- Packed data occupies `data[q+2 : q+packedLen]`.

Unpacking rules:

- Decode exactly 64 rows. A byte `what == 0x00` terminates the current row and advances to the next row.
- Any non-zero `what` starts a cell for channel `original = int(what & 0x1F)`.
- Optional fields appear in this order after `what`:
  1. `what&0x20 != 0`: `note` byte, then `instrument` byte.
  2. `what&0x40 != 0`: `volume` byte.
  3. `what&0x80 != 0`: `command` byte, then `info` byte.
- A truncated field or bytes remaining after row 64 fails with `E_BAD_S3M_PATTERN` at the packed-stream offset.
- Rows beyond 64 (a non-zero token after row 64) fail with `E_BAD_S3M_PATTERN` at the token offset.
- If `original` is not an active PCM channel, consume its bytes and discard the cell.
- Otherwise write to compact channel `channelMap[original]` at row-major index `row*Project.Channels + compact`.
- `Project.Patterns` has length `patternPtrCount`, each with `Rows = 64` and `Cells` length `64 * Project.Channels`.

Cell field mapping:

- `tracker.Cell{Note, Instrument, Effect, Param, Volume, VolumeSet}` starts zero-valued (`VolumeSet=false`).
- Note/instrument:
  - `note == 0` means no note (`Note=0`).
  - Otherwise `octave = note >> 4`, `semitone = note & 0x0F`. If `octave > 7` or `semitone > 11`, emit `W_BAD_S3M_NOTE` at the note byte and store `Note=0`.
  - Valid `noteIndex = octave*12 + semitone`; map to a MOD-compatible integer period with:
    ```text
    period = round(428 * 2^((48 - noteIndex) / 12))
    ```
    where S3M octave 4, semitone 0 (`note = 0x40`) maps to period `428`, one octave up halves the period, and the result is clamped to at least `1`.
  - `instrument == 0` stores `Instrument=0` (no sample change). If `instrument > instrumentCount`, emit `W_S3M_INSTRUMENT_OOB` at the instrument byte, store `Instrument=0`, and leave the channel's latched sample unchanged.
- Volume:
  - A missing volume field (or `volume == 0xFF`, meaning "ignore") leaves `VolumeSet=false`.
  - A present value `0..64` stores `Volume=v`, `VolumeSet=true`.
  - A present value `> 64` and `!= 0xFF` clamps to `64`, emits `W_VOLUME_CLAMPED` at the volume byte, and stores `Volume=64`, `VolumeSet=true`.
- Command/info mapping to existing sequencer effect codes:

| S3M command | Meaning | `Cell.Effect` | `Cell.Param` |
| --- | --- | ---: | --- |
| `0x01` | A: set speed | `0xF` | `info` when `info` is `1..31`; `info == 0` is ignored; `info > 31` emits `W_EFFECT_UNSUPPORTED` and drops the command |
| `0x02` | B: order jump | `0xB` | `info` |
| `0x03` | C: pattern break | `0xD` | `info` (existing `Dxx` BCD decoding) |
| `0x04` | D: volume slide | `0xA` | `info` |
| `0x05` | E: portamento down | `0x2` | `info` |
| `0x06` | F: portamento up | `0x1` | `info` |
| `0x07` | G: tone portamento | `0x3` | `info` |
| `0x08` | H: vibrato | `0x4` | `info` |
| `0x0A` | J: arpeggio | `0x0` | `info` |
| `0x0F` | O: sample offset | `0x9` | `info` |
| `0x14` | T: tempo | `0xF` | `info` |
| `0x18` | X: set panning | `0x8` | `min(info*2, 255)` |

- Any other S3M command emits `W_EFFECT_UNSUPPORTED` with message `S3M effect %02X is not supported` at the command byte and drops the effect; the cell still keeps its note/instrument/volume fields.
- When both a command and a volume are present, both are retained: volume uses `Cell.VolumeSet` and the command uses `Cell.Effect`/`Cell.Param`.

### Cell-volume sequencing and S3M order markers

The common `tracker.Cell` fields `Volume` and `VolumeSet` are added. MOD decoders always leave `VolumeSet=false`, so MOD behavior is unchanged.

In `sequencer.Build`:

- When `cell.VolumeSet` is true, apply the volume at the beginning of processing that cell, before note creation:
  - `state.volume = cell.Volume`;
  - append a `tracker.EventSetVolume` event with `Tick = row.Tick`, `Channel = channel`, `Volume = float64(cell.Volume)`, and the cell's `SourcePattern`/`SourceRow`;
  - a note-on created from the same cell uses the new volume;
  - if a note is active on the channel at that row (including one created in the same cell), append an amp automation point `(row.Tick, cell.Volume, prog=1)` to that note event's automation via the existing automation builder.
- Existing MOD `Cxx` handling remains unchanged and still emits its own `EventSetVolume` path; MOD cells do not set `VolumeSet`.
- In `simulateOrder`, when `project.Format == tracker.FormatS3M`, the order value `0xFE` is a silent skip marker: advance to the next order with `row=0` and do not emit `W_BAD_ORDER_ENTRY`. For MOD projects, the existing warning behavior is unchanged.
- A `0xFF` entry in `Project.Orders` still terminates playback exactly as before.

### `inspect`, `plan`, and `convert`

`inspect` uses the same flags (`--json`, `--strict`; `--assume-channels` is accepted but ignored for S3M).

Human output:

```text
mmpzify inspect: djdancer.mod
format: s3m
title: Rhythm is a dancer(ReMiX)
magic: SCRM channels: 16
song_length: 24 restart: 0
orders: 0 8 8 1 ...
patterns: 11
samples: 19
  S01 name="by DJ Varella...(06/96)" length=6500 volume=64 finetune=0 loop=0+0 sha256=<64 hex>
  ...
```

- `samples: <instrumentCount>` and sample lines `S01`..`S<instrumentCount>` use the existing sample-line format (length, volume, finetune=0, loop, sha256).
- JSON uses the existing `inspect` object fields with `"format":"s3m"`, `"magic":"SCRM"`, `"channels":<active>`, `"song_length":<SongLength>`, `"orders":[<first SongLength>]`, `"patterns":<patternPtrCount>`, `"samples":<instrumentCount>`.
- `plan` uses the existing flattening and tempo/event pipeline over the parsed S3M project; its JSON `format` is `"s3m"`.
- `convert` writes the same schema 1.2 `.mmp` and external WAV samples as MOD input using `SourceName` from the input basename and the existing output/overwrite/`--sample-dir` rules.
- `--strict` promotes S3M warnings to errors; no `.mmp` or WAV is written when parsing or sequencing fails.
- Parse/sequencing failures exit `4`, safety limits `7`, write failures `5`, missing input `3`, and usage errors `2`.
- A filename ending in `.mod` is never required to contain MOD data; conversion output still derives from the path stem.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `E_BAD_S3M_HEADER` | ERROR | bad signature bytes, unsupported sample type, invalid counts, no active PCM channels, empty timed order list |
| `E_TRUNCATED_S3M` | ERROR | S3M header/tables/instrument header/pattern header or packed data outside file |
| `E_BAD_S3M_PATTERN` | ERROR | malformed packed pattern row stream |
| `E_UNSUPPORTED_S3M_SAMPLE` | ERROR | packed ADPCM, stereo, or 16-bit S3M sample |
| `W_UNSUPPORTED_S3M_CHANNEL` | WARNING | channel setting `16..127` (Adlib channel) ignored |
| `W_UNSUPPORTED_S3M_INSTRUMENT` | WARNING | instrument type `2..7` (OPL/Adlib) skipped |
| `W_S3M_INSTRUMENT_OOB` | WARNING | pattern cell instrument exceeds `instrumentCount`; stored as `0` |
| `W_BAD_S3M_NOTE` | WARNING | note octave `> 7` or semitone `> 11`; note ignored |
| `W_SAMPLE_TRUNCATED` | WARNING | sample bytes end early; rest zero-padded |
| `E_TRUNCATED_SAMPLES` | ERROR | `W_SAMPLE_TRUNCATED` promoted under `--strict` |
| `W_LOOP_CLAMPED` | WARNING | sample loop outside sample length |
| `W_VOLUME_CLAMPED` | WARNING | instrument or cell volume above `64` |
| `W_EFFECT_UNSUPPORTED` | WARNING | unsupported S3M command or `Axx` speed above `31` |
| `W_BPM_CLAMPED` | WARNING | existing tempo clamp from `buildTempo` |

All diagnostics carry `Context.ByteOffset` where a source byte exists and the relevant pattern/row/channel context for cell-level diagnostics.

## Acceptance

Unit tests (`internal/s3m`):

- `mmpzify/internal/s3m/detect_test.go::TestDetectS3M`
- `mmpzify/internal/s3m/detect_test.go::TestHeaderFields`
- `mmpzify/internal/s3m/detect_test.go::TestOrderTrim`
- `mmpzify/internal/s3m/detect_test.go::TestChannelSelection`
- `mmpzify/internal/s3m/detect_test.go::TestHeaderErrors`
- `mmpzify/internal/s3m/instrument_test.go::TestInstrumentParapointers`
- `mmpzify/internal/s3m/instrument_test.go::TestSamplePCMUnsigned`
- `mmpzify/internal/s3m/instrument_test.go::TestSamplePCMSigned`
- `mmpzify/internal/s3m/instrument_test.go::TestSampleLoopClamp`
- `mmpzify/internal/s3m/instrument_test.go::TestSampleTruncated`
- `mmpzify/internal/s3m/instrument_test.go::TestUnsupportedSampleAndInstrument`
- `mmpzify/internal/s3m/pattern_test.go::TestPackedPatternRows`
- `mmpzify/internal/s3m/pattern_test.go::TestPatternChannelMap`
- `mmpzify/internal/s3m/pattern_test.go::TestNoteToPeriod`
- `mmpzify/internal/s3m/pattern_test.go::TestCellVolumeAndInstrument`
- `mmpzify/internal/s3m/pattern_test.go::TestEffectMapping`
- `mmpzify/internal/s3m/pattern_test.go::TestBadPatternStream`
- `mmpzify/internal/s3m/pattern_test.go::TestS3MWarnings`

Sequencer tests:

- `mmpzify/internal/sequencer/cell_volume_test.go::TestCellVolumeBeforeNote`
- `mmpzify/internal/sequencer/cell_volume_test.go::TestS3MOrderMarkerSkipped`
- `mmpzify/internal/sequencer/cell_volume_test.go::TestMODCellVolumeUnchanged`

CLI tests:

- `mmpzify/internal/cli/s3m_test.go::TestInspectS3MFixture`
- `mmpzify/internal/cli/s3m_test.go::TestInspectS3MJSON`
- `mmpzify/internal/cli/s3m_test.go::TestPlanS3MFixture`
- `mmpzify/internal/cli/s3m_test.go::TestConvertS3MFixture`
- `mmpzify/internal/cli/s3m_test.go::TestConvertS3MWAVs`
- `mmpzify/internal/cli/s3m_test.go::TestConvertS3MMisnamedMod`
- `mmpzify/internal/cli/s3m_test.go::TestS3MStrictFailure`
- `mmpzify/internal/cli/s3m_test.go::TestS3MUnsupportedSampleExitCode`
- `mmpzify/internal/cli/s3m_test.go::TestS3MHelpStillMODNeutral`

Fixtures:

- `testdata/s3m/one_sample.s3m` — valid small S3M with two active PCM channels from `channelSettings`, order list `[0, 0xFF]`, one unpacked PCM instrument with a 512-byte sample and c2spd `8287`, one packed pattern with a note, instrument, volume, and an effect; intentionally usable as a misnamed `.mod` copy in CLI tests.
- Tests may also construct malformed/truncated S3M byte slices in-memory for diagnostic coverage.

Human checkpoint:

```bash
make build
./bin/mmpzify inspect ~/mod/djdancer.mod
./bin/mmpzify plan ~/mod/djdancer.mod
./bin/mmpzify convert ~/mod/djdancer.mod --output build/djdancer.mmp
# open build/djdancer.mmp in LMMS and press play
```

## Out of scope

- OPL/Adlib instruments and Adlib channels (this spec warns or skips them).
- DP30ADPCM samples, stereo samples, and 16-bit S3M samples are excluded here and enabled by [`019`](019-s3m-sample-and-channel-extensions.md); until then they fail with `E_UNSUPPORTED_S3M_SAMPLE`.
- Initial S3M channel-left/right pan table application is excluded here and enabled by [`019`](019-s3m-sample-and-channel-extensions.md); explicit Xxx pan effects are mapped.
- S3M commands outside the mapping table; they emit `W_EFFECT_UNSUPPORTED` (additional commands are enabled by [`020`](020-s3m-extended-effects.md)).
- S3M pattern channels above the active PCM set; their cells are discarded.
- XM, IT, MED/OctaMED, DigiBooster, Sonic Arranger, and other tracker formats.
- Schema 1.3, `.mmpz`, embedded samples, and directory batch mode.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 015.1 Detect S3M and parse the header/order pipeline — `s3m.Detect`, header fields, channel settings, order trimming, metadata speed/tempo, and `inspect` S3M human/JSON output; `detect_test.go` and `TestInspectS3M*` pass.
- [x] 015.2 Parse S3M instruments and sample PCM — parapointers, PCM subset validation, signed/unsigned conversion, loops, truncation, SHA-256, and sample lines in `inspect`; `instrument_test.go` passes.
- [x] 015.3 Extend `tracker.Cell` and the sequencer with independent cell volume and S3M skip-marker behavior — `TestCellVolumeBeforeNote`, `TestS3MOrderMarkerSkipped`, `TestMODCellVolumeUnchanged` pass.
- [x] 015.4 Unpack S3M packed patterns into tracker cells — row/channel tokens, channel compaction, note-to-period mapping, instrument bounds, and cell fields; `pattern_test.go` pattern tests pass.
- [x] 015.5 Map S3M commands into sequencer effects — A/B/C/D/E/F/G/H/J/O/T/X table, unsupported-effect warnings, and `plan` integration; `TestEffectMapping`, `TestS3MWarnings`, and `TestPlanS3MFixture` pass.
- [ ] 015.6 Wire S3M dispatch through `inspect`, `plan`, and `convert` — format precedence, misnamed `.mod` input, strict promotion, WAV export, and exit codes; `s3m_test.go` CLI tests pass.
- [ ] 015.7 Update `README.md` and `README-PT.md` for S3M input — supported formats table, S3M subset/limitations, command examples, and matching Portuguese sections.
