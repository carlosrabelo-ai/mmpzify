# 000 — Constitution

- Status: `done`
- Depends on: none

## Goal

Lock the Go architecture, CLI-only surface, MOD/S3M-to-`.mmp` scope, data models, domain invariants, and project layout so implementations do not drift across specifications.

## Language

Code, comments, commit messages, documentation, and technical files are English. Files named `*-PT.md` are Brazilian Portuguese.

## Workspace

This is a single Go module using the structured `cmd/internal` layout inside the `mmpzify/` source directory.

| Directory / File | Role |
| --- | --- |
| `go.mod` | Module definition at the repository root |
| `Makefile` | Build, test, lint, format, install, and quality entry points |
| `.make/` | Bash helpers (`build.sh`, `test.sh`, `lint.sh`, `fmt.sh`, `fmt-check.sh`, `quality.sh`, `clean.sh`, `install.sh`, `uninstall.sh`) |
| `bin/` | Compiled binary output (`bin/.gitkeep` tracks the directory), git-ignored |
| `LICENSE` | MIT license text at the repository root |
| `mmpzify/cmd/mmpzify/main.go` | CLI entry point, at most 50 lines |
| `mmpzify/internal/cli/` | Subcommand parsing and dispatch |
| `mmpzify/internal/tracker/` | Common project, pattern, sample, plan, and event model |
| `mmpzify/internal/mod/` | ProTracker 31-sample and SoundTracker 15-sample MOD parser |
| `mmpzify/internal/s3m/` | ScreamTracker III (S3M) parser (`015`) |
| `mmpzify/internal/sequencer/` | Order simulation, tempo, channel state, effects |
| `mmpzify/internal/lmms/` | LMMS schema 1.2 XML writer, sample/track layout, `.mmp` export |
| `mmpzify/internal/wav/` | 16-bit PCM WAV writer |
| `mmpzify/internal/diag/` | Diagnostics and stable codes |
| `mmpzify/internal/textcodec/` | MOD title/sample-name text decoding |
| `mmpzify/internal/version/` | Version constants |
| `testdata/` | Input fixtures and golden output (`testdata/mod/`, `testdata/s3m/`, `testdata/golden/`) |
| `specs/` | Architectural specifications governing the project |
| `README.md` | English project documentation |
| `README-PT.md` | Brazilian Portuguese project documentation |

## Target environment & Go standards

- **Toolchain**: Go 1.23+.
- **External dependencies**: Standard library only.
- **Formatting & Quality**: `make quality` runs `gofmt -l`, `go vet ./...`, and `go test ./...`.
- **Architecture & Entry Point**: `mmpzify/cmd/mmpzify/main.go` parses process arguments, calls `cli.Run`, and exits with the returned code. It contains no conversion logic.
- **CLI only**: No GUI, TUI, web server, or display dependency.
- **Error handling**: Return errors with context using `%w`; never panic in library code. `main` may exit non-zero but never panics for user input.
- **Determinism**: No timestamps, random values, network access, or map-iteration-dependent output in generated XML. Attribute order, track order, automation order, and IDs are explicit.
- **Atomic output**: The `.mmp` file is written to a temporary sibling and renamed into place; a failed write leaves no partial output.

## Supported inputs and scope

Both 31-sample ProTracker MOD files, 4-channel 15-sample SoundTracker MOD files, and ScreamTracker III (S3M) modules are in scope.

| Family | Extensions / signature | Status |
| --- | --- | --- |
| 31-sample MOD | any path, magic table in `003` | In scope |
| 15-sample SoundTracker MOD | any path, no magic, 4 channels (`013`) | In scope |
| ScreamTracker III (S3M) | any path, `0x1A 0x10` header and `SCRM` signature at `0x2C` (`015`, extended `019`–`020`) | In scope, PCM/effects subset defined by `015`, `019`, `020` |
| `FLT8` split layout | magic `FLT8` | Out of scope (`E_UNSUPPORTED_LAYOUT`) |
| MED/OctaMED, DigiBooster, Sonic Arranger | `.med`, `.mmd*`, `.dbm`, `.sa` | Out of scope |
| Synth/chip trackers (AHX, HVL, TFMX, etc.) | various | Out of scope |
| XM, IT | various | Out of scope |

Input format is detected from file content, not the filename extension; a misnamed S3M file such as `djdancer.mod` is parsed as S3M. S3M OPL/Adlib instruments and DP30ADPCM remain outside the supported subset; 16-bit/stereo PCM and initial channel panning are defined by `019`, and additional effects by `020`.

The product output is `.mmp` only (UTF-8 LMMS XML schema 1.2). `.mmpz`, schema 1.3, embedded samples, and directory-scanning/output-directory batch modes are out of scope; positional multi-file conversion (`convert <file>...`) is supported by `014`.

## MOD constants

| Constant | Value | Meaning |
| --- | ---: | --- |
| `SampleCount` | 31 | Sample headers in the 31-sample format |
| `SampleHeaderSize` | 30 | Bytes per sample header |
| `SampleHeaderBase` | 20 (`0x14`) | Offset of sample header 1 |
| `HeaderSize` | 1084 (`0x43C`) | Bytes before pattern data |
| `SongLengthOffset` | 950 (`0x3B6`) | Song length byte |
| `RestartOffset` | 951 (`0x3B7`) | Restart byte |
| `OrderTableOffset` | 952 (`0x3B8`) | 128 order-table entries |
| `OrderTableSize` | 128 | Order-table entries |
| `MagicOffset` | 1080 (`0x438`) | Four-byte format tag |
| `PatternDataOffset` | 1084 (`0x43C`) | First pattern cell |
| `PatternRows` | 64 | Rows per MOD pattern |
| `CellSize` | 4 | Bytes per MOD cell |
| `MaxChannels` | 32 | Highest accepted channel count |
| `MaxPatterns` | 128 | Highest accepted pattern count |
| `SampleCount15` | 15 | Sample headers in the 15-sample SoundTracker format (`013`) |
| `Channels15` | 4 | Fixed channel count in the 15-sample SoundTracker format (`013`) |
| `HeaderSize15` | 600 (`0x258`) | Bytes before pattern data in the 15-sample format (`013`) |
| `SongLengthOffset15` | 470 (`0x1D6`) | Song length byte in the 15-sample format (`013`) |
| `RestartOffset15` | 471 (`0x1D7`) | Restart byte in the 15-sample format (`013`) |
| `OrderTableOffset15` | 472 (`0x1D8`) | Order-table offset in the 15-sample format (`013`) |
| `PatternDataOffset15` | 600 (`0x258`) | First pattern cell in the 15-sample format (`013`) |

## Amiga timing and pitch

| Constant | Value | Meaning |
| --- | ---: | --- |
| `AmigaClock` | 3546894.6 | PAL Paula playback clock in Hz |
| `ReferencePeriod` | 428 | ProTracker C-2 period |
| `ReferenceRate` | 8287.14 | `AmigaClock / ReferencePeriod`; stored as integer `8287` in `tracker.Sample.Rate` |
| `DefaultBPM` | 125 | ProTracker default tempo |
| `DefaultSpeed` | 6 | ProTracker default ticks per row |
| `KeyOffset` | 57 | LMMS key for zero pitch offset |
| `MaxDetuning` | 60 | Maximum per-note detuning in semitones |
| `MinPeriod` | 113 | Lowest accepted ProTracker period |
| `MaxPeriod` | 856 | Highest accepted ProTracker period |

- `pitch_semitones = 12 * log2(ReferencePeriod / period)`.
- `key_raw = KeyOffset + pitch_semitones`.
- `note_key = clamp(round(key_raw), 0, 127)`; `detune0 = key_raw - note_key`.
- `bpm_lmms = 6 * bpm_mod / speed`, clamped to `10..999`.
- One normal MOD row occupies `12` LMMS ticks.

## LMMS schema 1.2 and note ranges

| Constant | Value | Meaning |
| --- | ---: | --- |
| `TicksPerBeat` | 48 | LMMS ticks per quarter note |
| `TicksPerBar` | 192 | LMMS ticks per 4/4 bar |
| `TicksPerRow` | 12 | LMMS ticks per normal MOD row |
| `DefaultBasenote` | 57 | LMMS AudioFileProcessor basenote |
| `NoteMinKey` | 0 | Minimum LMMS key |
| `NoteMaxKey` | 127 | Maximum LMMS key |
| `NoteMaxVolume` | 200 | Maximum LMMS note volume |
| `NoteDefaultVolume` | 100 | LMMS note volume unity |
| `PanMin` | -100 | Minimum LMMS pan |
| `PanMax` | 100 | Maximum LMMS pan |
| `Schema12Version` | `"1.0"` | Root `version` |
| `Schema12Creator` | `"1.2.2"` | Root `creatorversion` |
| `Creator` | `"mmpzify"` | Root `creator` |
| `TempoObjectID` | `2001` | `<bpm>` model ID |

- Root element: `<lmms-project creator="mmpzify" creatorversion="1.2.2" version="1.0" type="song">`.
- Schema 1.2 uses `<pattern type="1">` for melody clips and `<automationpattern>` for automation.
- Track types used: `0` instrument track, `5` automation track.
- Embedded sample data is out of scope. External samples are 16-bit little-endian PCM WAV files referenced by absolute path in `src`.
- Automation IDs: per-track `amp`/`pan` use `1000–1999`; tempo uses `2001`; `3000+` is reserved.

## Export layout (v1)

- One AudioFileProcessor instrument track per used `(channel, sample, offset)` pair with a non-empty sample.
- Instrument tracks are ordered by `(channel, sample, offset)` ascending.
- Channels with no audible non-empty sample produce no track.
- Each note belongs to the track for its `(channel, sample, offset)` pair.
- Volume and pan effects use per-track automation values in the `1000–1999` ID range.
- Tempo changes use one `AUTO Tempo` automation track (`type="5"`) with ID `2001`.
- A channel is monophonic: a new note on the same channel cuts the previous note at the same tick.

## Safety limits

| Limit | Value | Action |
| --- | ---: | --- |
| Input file size | 64 MiB | reject with `E_INPUT_TOO_LARGE` |
| MOD channels | 32 | reject with `E_BAD_CHANNELS` |
| MOD patterns | 128 | reject with `E_BAD_ORDER` |
| Sequenced rows | 1,000,000 | abort with `E_ROW_LIMIT` |
| Sample offset variants | 64 | warn (`W_SAMPLE_VARIANT_LIMIT`) and ignore further variants |
| Generated XML size | 512 MiB | abort with `E_XML_TOO_LARGE` |

## Common tracker model

All parsing populates `internal/tracker` types.

```go
package tracker

type Format string

const FormatMOD Format = "mod"
const FormatS3M Format = "s3m"

const (
    ReferenceRate   = 8287.14
    KeyOffset       = 57
    ReferencePeriod = 428
    MaxDetuning     = 60.0
)

type Project struct {
    Format       Format
    SourcePath   string
    SourceSHA256 string
    Title        string
    Channels     int
    SongLength   int
    Restart      int
    Orders       []int
    Patterns     []Pattern
    Samples      []Sample // length 32; index 0 is unused, 1..31 are samples
    ChannelPan   []int    // optional initial LMMS pan -100..100 per channel; nil = center
    Metadata     map[string]string
}

type Pattern struct {
    Rows  int
    Cells []Cell // row-major, Channels cells per row
}

type Cell struct {
    Note       int // raw MOD period or 0
    Instrument int
    Effect     int
    Param      int
    Volume     int  // S3M cell volume 0..64 when VolumeSet is true
    VolumeSet  bool // MOD cells leave this false
}

type Sample struct {
    Index       int
    Name        string
    Length      int // bytes
    PCM         []byte // signed 8-bit little-endian samples in v1
    BitDepth    int // 8
    Channels    int // 1
    Rate        int // 8287
    LoopStart   int // frames
    LoopLength  int // frames
    LoopEnabled bool
    Volume      int // 0..64
    Pan         int
    Finetune    int // -8..7
    SHA256      string
}

type Plan struct {
    Project    *Project
    Channels   []ChannelPlan
    Tempo      []TempoPoint
    Automation []TrackAutomation
    Variants   []SampleVariant
    TotalTicks int
    UsedPairs  []Pair
}

type Pair struct {
    Channel  int
    Sample   int
    Offset   int
    Filtered bool
    Mutation int // per-sample EFx snapshot generation; 0 = original
}

type ChannelPlan struct {
    Index  int
    Events []Event
}

type EventKind int

const (
    EventNoteOn EventKind = iota
    EventSetVolume
    EventSetPan
)

type Event struct {
    Kind          EventKind
    Tick          int
    Channel       int
    Sample        int
    Offset        int
    Filtered      bool
    Mutation      int
    Period        int
    Key           int
    Detune        float64
    DetunePoints  []DetunePoint
    Volume        float64
    Pan           int
    Duration      int
    Cut           bool
    CutTick       int
    SampleVolume  float64
    SourcePattern int
    SourceRow     int
}

type DetunePoint struct {
    Tick  int
    Value float64
    Prog  int
}

type TempoPoint struct {
    Tick    int
    BPM     int
    Speed   int
    BPMLmms float64
}

type AutomationPoint struct {
    Tick  int
    Value float64
    Prog  int
}

type TrackAutomation struct {
    Channel int
    Sample  int
    Offset  int
    Amp     []AutomationPoint
    Pan     []AutomationPoint
}

type SampleVariant struct {
    Channel  int
    Sample   int
    Offset   int
    Filtered bool
    Mutation int
    Data     Sample
}
```

```go
package diag

type Severity int

const (
    Info Severity = iota
    Warning
    Error
)

type Context struct {
    ByteOffset int
    Pattern    int
    Row        int
    Channel    int
    Sample     int
    Effect     int
    Param      int
}

type Diagnostic struct {
    Code     string
    Severity Severity
    Message  string
    Context  Context
}
```

## Module contracts

```text
mod.Parse -> tracker.Project -> sequencer.Build -> tracker.Plan -> lmms.Export -> .mmp + WAV files
```

```go
package mod

type Options struct {
    AssumeChannels int
    Strict         bool
    MaxFileSize    int64
}

func ParseFile(path string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
func ParseBytes(data []byte, source string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
```

```go
package s3m

type Options struct {
    Strict      bool
    MaxFileSize int64
}

func Detect(data []byte) bool
func ParseFile(path string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
func ParseBytes(data []byte, source string, opts Options) (*tracker.Project, []diag.Diagnostic, error)
```

```go
package sequencer

type Options struct {
    MaxRows           int
    DXXWrap           bool
    MaxSampleVariants int
}

func Build(project *tracker.Project, opts Options) (*tracker.Plan, []diag.Diagnostic)
```

```go
package lmms

type ExportOptions struct {
    OutputPath  string
    SampleDir   string
    WAVRate     int
    Interp      int
    MaxXMLBytes int
    Overwrite   bool
    SourceName  string
}

func Export(plan *tracker.Plan, opts ExportOptions) error
```

- `internal/mod` parses MOD bytes into `*tracker.Project`.
- `internal/s3m` parses S3M bytes into `*tracker.Project`.
- `internal/sequencer` consumes `*tracker.Project` and returns `*tracker.Plan`.
- `internal/lmms` consumes `*tracker.Plan` and writes `.mmp` and external WAV files; it never parses tracker modules.
- `internal/cli` orchestrates format detection, parsing, sequencing, and export.

## Diagnostics and options contract

- Diagnostic codes are stable strings prefixed with `E_` (error) or `W_` (warning).
- Diagnostics print to stderr as `mmpzify: <CODE>: <message>\n`.
- Pure argument/usage errors print as `mmpzify: <message>\n` and exit `2`.
- `--strict` promotes every warning produced by parsing, sequencing, or export planning to an error. When a promoted warning exists, no output file or WAV file is written and the exit code is `4` (for inspect/plan/convert).
- `--json` prints one JSON object on stdout and no human summary on stdout.

## Command vocabulary

| Command / flag | Introduced by | Contract |
| --- | --- | --- |
| `--version` | `001` | Print `mmpzify 0.1.0` and exit 0 |
| `--help` | `001` | Print usage and exit 0 |
| `inspect <file>` | `003`, extended `004`, `015` | Print module header, sample summary, pattern count, and sample hashes |
| `plan <file>` | `005`, extended `015` | Print flattened order, tempo points, and channel events |
| `convert <file> [<file>...]` | `006`, completed `011`, extended `014`, `015` | Convert one or more MOD or S3M files to `.mmp` plus external WAV samples |
| `--json` | `003` | Machine-readable stdout for `inspect`, `plan`, `convert` |
| `--strict` | `003` | Promote warnings to errors |
| `--assume-channels N` | `003` | Override MOD channel count (`1..32`); ignored for S3M |
| `--output`, `-o` | `006` | Exact `.mmp` output path; valid only with one input; default `<input dir>/<stem>/<stem>.mmp` |
| `--overwrite` | `006` | Replace an existing output or target WAV |
| `--interp 0\|1\|2` | `006` | AFP interpolation mode (default `1`) |
| `--dxx-wrap` | `005` | Wrap `Dxx` on the last order to order 0 |
| `--max-rows N` | `005` | Sequencer row safety limit override (default `1,000,000`) |
| `--sample-dir <dir>` | `007` | External WAV directory; default is the default output folder when `--output` is omitted, otherwise `<output stem>.samples` |
| `--wav-rate <hz>` | `007` | Override external WAV sample rate (`0` = sample rate) |

## Exit codes

| Code | Meaning |
| ---: | --- |
| `0` | Success |
| `2` | Invalid usage or arguments |
| `3` | Input missing or unreadable |
| `4` | Parse or sequencing error (including strict-promoted warnings) |
| `5` | Export or write error |
| `7` | Safety limit exceeded (`E_INPUT_TOO_LARGE`, `E_ROW_LIMIT`, `E_XML_TOO_LARGE`) |

## Specs are the definition

Behavior is whatever the spec text says. A spec does not point to an external repository, source tree, or unstated tool. All interfaces, byte layouts, XML schemas, formulas, limits, and error messages live within these files.

## Tests & validation

- **Unit tests**: `go test ./...`, table-driven, same package as the code.
- **Fixtures**: `testdata/mod` for MOD inputs, `testdata/golden` for normalized golden schema 1.2 XML.
- **Determinism**: same input, options, and output path produce byte-identical XML and WAV files.
- **LMMS smoke**: optional manual open/play check in LMMS 1.2.2 or newer; not required for `make quality`.
- **Quality gate**: `make quality` runs formatting check, `go vet ./...`, and `go test ./...`.

## Work order

Specs follow numerical order: `000` through `020`.

- Specs begin as `draft` or `specified`.
- Exactly one spec is `implementing` at a time.
- Tasks are checked off one by one, with passing tests before marking the spec `done`.
- Promote the next spec only on the next implementation turn after marking the current spec `done`.

## Out of scope

- `FLT8`, MED/OctaMED, DigiBooster, Sonic Arranger, and synth/chip trackers.
- LMMS schema 1.3, `.mmpz`, embedded sample data, and relative external paths.
- Directory scanning, output-directory batch flags (`--outdir`), concurrency, watch mode, and dry-run.
- XM, IT, and non-Amiga tracker formats.
- S3M features excluded by `015`, `019`, and `020`: OPL/Adlib instruments, DP30ADPCM, and the unsupported S3M commands/subcommands listed in `020`.
- GUI, TUI, web UI, audio preview, Debian packaging, and `--validate`.

## Tasks

None. This constitution is inherited by all subsequent specifications.
