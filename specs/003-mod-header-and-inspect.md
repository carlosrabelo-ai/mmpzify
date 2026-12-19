# 003 — MOD header and inspection

- Status: `done`
- Depends on: `001`, `002`

## Goal

A user can run `mmpzify inspect <file.mod>` and see the detected MOD header, magic, channel count, song length, order preview, and all 31 sample headers.

## Invariants

From [000-constitution.md](000-constitution.md):

- All MOD multi-byte fields are big-endian.
- MOD limits: 31 samples, 128 order entries, 64 rows per pattern, 32 channels.
- Sample PCM is signed 8-bit; this spec stores headers only.
- Diagnostics have stable codes and byte offsets.
- `--strict` promotes warnings to errors.
- Common types come from `internal/tracker` and `internal/diag`.
- This spec defines the 31-sample ProTracker layout; the 15-sample SoundTracker layout is defined by [`013`](013-15-sample-soundtracker.md).

Local invariants:

- Header reads never index outside the input buffer.
- Files shorter than 1084 bytes fail with `E_TOO_SHORT`.
- Parsed text is UTF-8; the parser does not mutate the input buffer.
- `tracker.Project.Samples` has length 32; index 0 is unused.
- `tracker.Project.Orders` contains only the first `SongLength` order-table entries.

## Behavior

### Package API

```go
package mod

type Options struct {
    AssumeChannels int
    Strict         bool
    MaxFileSize    int64 // 0 means 64 MiB
}

func ParseFile(path string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
func ParseBytes(data []byte, source string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
```

`ParseFile` reads the file, computes SHA-256, sets `Project.SourcePath` and `Project.SourceSHA256`, and delegates to `ParseBytes`. `ParseBytes` applies the same size and safety limits using `len(data)`, sets `Project.SourcePath = source`, and leaves `SourceSHA256` empty.

### Byte reader

```go
package mod

type reader struct {
    data []byte
    pos  int
}

func (r *reader) remaining() int
func (r *reader) require(n int) bool
func (r *reader) u8() int
func (r *reader) u16be() int
func (r *reader) u32be() int
func (r *reader) bytes(n int) []byte
func (r *reader) seek(offset int)
```

- `u16be` uses `encoding/binary.BigEndian.Uint16`.
- `u32be` uses `encoding/binary.BigEndian.Uint32`.
- A failed `require` returns false; the parser emits a diagnostic and stops.
- Never use `encoding/binary.LittleEndian` for MOD fields.

### File-level validation

- Empty input fails with `E_EMPTY`.
- Files larger than 64 MiB (or `opts.MaxFileSize` when positive) fail with `E_INPUT_TOO_LARGE`.
- Inputs shorter than 1084 bytes fail with `E_TOO_SHORT` (15-sample layout support is defined by `013`; a valid 15-sample file is also larger than 1084 bytes).
- `--assume-channels` accepts only `1..32`; any other positive or negative value fails with `E_BAD_CHANNELS`.

### Header layout

| Offset | Size | Field | Type |
| ---: | ---: | --- | --- |
| `0x0000` | 20 | `Title` | bytes |
| `0x0014` | 930 | sample headers | 30 bytes each |
| `0x03B6` | 1 | `SongLength` | uint8 |
| `0x03B7` | 1 | `Restart` | uint8 |
| `0x03B8` | 128 | order table | uint8[128] |
| `0x0438` | 4 | magic | bytes |
| `0x043C` | variable | pattern data | bytes |

### Sample header layout

For sample `i` in `1..31`, at `0x0014 + 30*(i-1)`:

| Offset | Size | Field | Meaning |
| ---: | ---: | --- | --- |
| `+0x00` | 22 | `Name` | NUL-padded text |
| `+0x16` | 2 | length words | uint16 BE; bytes = words × 2 |
| `+0x18` | 1 | finetune nibble | low nibble; 8..15 becomes -8..-1 |
| `+0x19` | 1 | volume | 0..64; clamp with warning |
| `+0x1A` | 2 | loop start words | uint16 BE; bytes = words × 2 |
| `+0x1C` | 2 | loop length words | uint16 BE; bytes = words × 2 |

`finetune = nibble > 7 ? nibble - 16 : nibble`.

`loopEnabled = loopLengthWords > 1 && loopStartBytes < lengthBytes && loopStartBytes+loopLengthBytes <= lengthBytes`.

Loop clamping:

- If `loopLengthWords > 1` and `loopStartBytes >= lengthBytes`: disable the loop, set `loopLength = 0`, emit `W_LOOP_CLAMPED`.
- If `loopLengthWords > 1` and `loopStartBytes+loopLengthBytes > lengthBytes`: clamp `loopLength = lengthBytes - loopStartBytes`, emit `W_LOOP_CLAMPED`; keep the loop enabled only when the clamped length is greater than zero.
- If `loopLengthWords <= 1`: disable the loop without a warning.

Populate `tracker.Sample` fields; `PCM` remains nil and `SHA256` remains empty until `004`.

### Magic and channel count

The magic is read at `0x0438..0x043B`. If `opts.AssumeChannels > 0`, it overrides magic detection and must be in `1..32`.

| Magic | Channels |
| --- | ---: |
| `M.K.`, `M!K!`, `M&K!`, `N.T.`, `4CHN`, `FLT4` | 4 |
| `6CHN` | 6 |
| `8CHN`, `CD81`, `OKTA`, `OCTA` | 8 |
| `TDZ1`, `TDZ2`, `TDZ3` | 1, 2, 3 |
| `<d>CHN` where `<d>` is an ASCII digit `1`..`9` | `<d>` |
| `<dd>CH` or `<dd>CN` where `<dd>` is two ASCII digits with value `10..32` | `<dd>` |

- `FLT8` fails with `E_UNSUPPORTED_LAYOUT`.
- Any other value fails with `E_BAD_MAGIC`.
- A parsed two-digit channel count outside `1..32` fails with `E_BAD_CHANNELS`.

### Text decoding

```go
package textcodec

// Decode converts NUL-terminated Amiga text to UTF-8.
func Decode(data []byte) string
```

1. Truncate at the first `0x00` byte.
2. Strip trailing spaces (`0x20`).
3. For each remaining byte:
   - bytes `0x00..0x08`, `0x0B`, `0x0C`, and `0x0E..0x1F` become `_`;
   - byte `0x7F` becomes `U+2302`;
   - bytes `0x80..0xFF` map through the CP437 table below;
   - all other bytes become the Unicode code point with the same value.
4. Store UTF-8 in the IR.

CP437 high-byte table (`U+` code points for byte values `0x80..0xFF`):

```text
0x80: 00C7 00FC 00E9 00E2 00E4 00E0 00E5 00E7 00EA 00EB 00E8 00EF 00EE 00EC 00C4 00C5
0x90: 00C9 00E6 00C6 00F4 00F6 00F2 00FB 00F9 00FF 00D6 00DC 00A2 00A3 00A5 20A7 0192
0xA0: 00E1 00ED 00F3 00FA 00F1 00D1 00AA 00BA 00BF 2310 00AC 00BD 00BC 00A1 00AB 00BB
0xB0: 2591 2592 2593 2502 2524 2561 2562 2556 2555 2563 2551 2557 255D 255C 255B 2510
0xC0: 2514 2534 252C 251C 2500 253C 255E 255F 255A 2554 2569 2566 2560 2550 256C 2567
0xD0: 2568 2564 2565 2559 2558 2552 2553 256B 256A 2518 250C 2588 2584 258C 2590 2580
0xE0: 03B1 00DF 0393 03C0 03A3 03C3 00B5 03C4 03A6 0398 03A9 03B4 221E 03C6 03B5 2229
0xF0: 2261 00B1 2265 2264 2320 2321 00F7 2248 00B0 2219 00B7 221A 207F 00B2 25A0 00A0
```

### Header IR

The parser fills:

```go
project.Format = tracker.FormatMOD
project.Title = textcodec.Decode(data[0:20])
project.Channels = detectedChannels
project.SongLength = int(data[0x03B6]) // must be 1..128
project.Restart = int(data[0x03B7])
project.Orders = copy of data[0x03B8 : 0x03B8+SongLength]
project.Metadata["magic"] = string(data[0x0438:0x043C])
project.Samples = make([]tracker.Sample, 32)
```

`SongLength` outside `1..128` fails with `E_BAD_SONG_LENGTH`.

`tracker.Sample` fields filled in this spec:

```go
Index       = i
Name        = textcodec.Decode(header[0:22])
Length      = lengthWords * 2
BitDepth    = 8
Channels    = 1
Rate        = int(tracker.ReferenceRate) // 8287
LoopStart   = loopStartBytes
LoopLength  = loopLengthBytes
LoopEnabled = loopEnabled
Volume      = clamped volume
Finetune    = signed nibble
```

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `E_EMPTY` | ERROR | empty file |
| `E_TOO_SHORT` | ERROR | fewer than 1084 bytes |
| `E_INPUT_TOO_LARGE` | ERROR | input exceeds 64 MiB |
| `E_BAD_CHANNELS` | ERROR | channel count outside 1..32 |
| `E_BAD_MAGIC` | ERROR | unknown magic and no override |
| `E_BAD_SONG_LENGTH` | ERROR | `SongLength == 0` or `> 128` |
| `E_UNSUPPORTED_LAYOUT` | ERROR | `FLT8` or non-printable/unsupported layout |
| `W_VOLUME_CLAMPED` | WARNING | sample volume > 64 |
| `W_LOOP_CLAMPED` | WARNING | loop range exceeds sample length |

Every diagnostic carries `Context.ByteOffset` when a byte offset exists.

Under `Strict`, all warnings are promoted to `Error`, parsing fails with a non-nil error, and the caller exits `4`.

### CLI `inspect`

```bash
mmpzify inspect <file> [--json] [--strict] [--assume-channels N]
```

Flags:

| Flag | Meaning |
| --- | --- |
| `--json` | Print JSON to stdout |
| `--strict` | Promote warnings to errors |
| `--assume-channels N` | Override channel count (1..32) |

Usage errors (exit `2`, stderr):

```text
mmpzify: unknown argument: <arg>
mmpzify: missing value for --assume-channels
mmpzify: invalid value for --assume-channels: <value>
mmpzify: inspect accepts one file
mmpzify: inspect requires a file
```

Output for success:

```text
mmpzify inspect: song.mod
format: mod
title: <title>
magic: M.K. channels: 4
song_length: 3 restart: 127
orders: 0 1 0
samples: 31
  S01 name="bass" length=1024 volume=64 finetune=0 loop=0+1024
  S02 name="" length=0 volume=0 finetune=0 loop=0+0
  ...
```

- Print every sample `S01`..`S31` (1-based, two-digit).
- `name` is printed as a Go double-quoted string.
- `loop=<start>+<length>` uses byte units.
- `orders` prints the `SongLength` entries separated by single spaces.
- On diagnostics, print `mmpzify: <CODE>: <message>` to stderr; errors exit `4` (or `7` for safety-limit codes).
- Read failures print `mmpzify: <error>` to stderr and exit `3`.

`--json` prints one object and no human output:

```json
{"ok":true,"format":"mod","title":"...","magic":"M.K.","channels":4,"song_length":3,"restart":127,"orders":[0,1,0],"samples":31}
```

## Acceptance

Unit tests:

- `mmpzify/internal/mod/reader_test.go::TestU16BE`
- `mmpzify/internal/mod/reader_test.go::TestBounds`
- `mmpzify/internal/mod/magic_test.go::TestKnownMagics`
- `mmpzify/internal/mod/magic_test.go::TestXCHNFamily`
- `mmpzify/internal/mod/magic_test.go::TestAssumeChannelsLimit`
- `mmpzify/internal/mod/magic_test.go::TestFLT8Unsupported`
- `mmpzify/internal/mod/magic_test.go::TestBadMagic`
- `mmpzify/internal/mod/header_test.go::TestHeaderOffsets`
- `mmpzify/internal/mod/header_test.go::TestSampleHeaders`
- `mmpzify/internal/mod/header_test.go::TestSourceSHA256`
- `mmpzify/internal/mod/header_test.go::TestEmptyAndTooShort`
- `mmpzify/internal/mod/header_test.go::TestSongLengthValidation`
- `mmpzify/internal/mod/header_test.go::TestInputTooLarge`
- `mmpzify/internal/mod/header_test.go::TestVolumeAndLoopClamp`
- `mmpzify/internal/mod/header_test.go::TestStrictPromotion`
- `mmpzify/internal/textcodec/textcodec_test.go::TestNULTrimAndControlReplacement`
- `mmpzify/internal/textcodec/textcodec_test.go::TestCP437Mapping`

Integration tests:

- `mmpzify/internal/cli/inspect_test.go::TestInspectOneSampleFixture`
- `mmpzify/internal/cli/inspect_test.go::TestInspectJSON`
- `mmpzify/internal/cli/inspect_test.go::TestInspectBadMagicExitCode`
- `mmpzify/internal/cli/inspect_test.go::TestInspectUnsupportedLayout`
- `mmpzify/internal/cli/inspect_test.go::TestInspectUsageErrors`
- `mmpzify/internal/cli/inspect_test.go::TestInspectMissingFileExitCode`
- `mmpzify/internal/cli/inspect_test.go::TestInspectStrict`
- `mmpzify/internal/cli/inspect_test.go::TestInspectAssumeChannels`

Fixtures:

- `testdata/mod/one_sample.mod` — 4-channel `M.K.` module with one 512-byte sample in slot 1, `SongLength=1`, order `[0]`, one pattern containing a C-2 note (period 428) on channel 0 row 0.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `E_EMPTY`, `E_TOO_SHORT` | `TestEmptyAndTooShort` |
| `E_INPUT_TOO_LARGE` | `TestInputTooLarge` |
| `E_BAD_CHANNELS` | `TestAssumeChannelsLimit` |
| `E_BAD_MAGIC` | `TestBadMagic`, `TestInspectBadMagicExitCode` |
| `E_BAD_SONG_LENGTH` | `TestSongLengthValidation` |
| `E_UNSUPPORTED_LAYOUT` | `TestFLT8Unsupported`, `TestInspectUnsupportedLayout` |
| `W_VOLUME_CLAMPED`, `W_LOOP_CLAMPED` | `TestVolumeAndLoopClamp`, `TestStrictPromotion` |

Human checkpoint:

```bash
make build
./bin/mmpzify inspect testdata/mod/one_sample.mod
```

## Out of scope

- Pattern cell decoding and sample PCM extraction, including SHA-256 and pattern count (`004`).
- Order simulation and tempo (`005`).
- LMMS XML and convert (`006`).
- 15-sample SoundTracker support (added by [`013`](013-15-sample-soundtracker.md)) and `FLT8` split layouts (out of v1 scope).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 003.1 Implement the MOD byte reader — big-endian reads, bounds checks, seek; `TestU16BE` and `TestBounds` pass.
- [x] 003.2 Implement magic and channel detection — table entries, `xCHN`/`xxCH`/`xxCN`, `--assume-channels` limits, `FLT8` rejection; magic tests pass.
- [x] 003.3 Parse header and sample headers into `tracker.Project` — offsets, limits, `SongLength`, `Restart`, `Orders`, sample fields; header tests pass.
- [x] 003.4 Implement the text codec — NUL trim, CP437 mapping, control replacement; textcodec tests pass.
- [x] 003.5 Implement header diagnostics and strict promotion — stable codes, severities, byte offsets; diagnostic tests pass.
- [x] 003.6 Implement the `inspect` command and fixture — exact summary/JSON, flags (`--json`, `--strict`, `--assume-channels`), usage errors, and exit codes; CLI inspect tests pass.
