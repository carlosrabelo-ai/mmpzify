# 006 — LMMS project and convert

- Status: `done`
- Depends on: `002`, `005`

## Goal

A user can run `mmpzify convert <file.mod>` and get a valid schema 1.2 `.mmp` project inside a folder named after the input stem (`<input dir>/<stem>/<stem>.mmp`) containing one placeholder instrument track and one empty pattern per MOD channel.

## Invariants

From [000-constitution.md](000-constitution.md):

- Output is UTF-8 LMMS XML schema 1.2 only; `.mmpz` is rejected.
- Root attributes: `creator="mmpzify"`, `creatorversion="1.2.2"`, `version="1.0"`, `type="song"`.
- Generated XML is deterministic and written atomically.
- Exit codes follow the global table.
- The converter never overwrites the input file.
- A failed write leaves no partial output or temporary file.

Local invariants:

- The XML writer emits attributes in call order; no map iteration decides order.
- Text attributes are XML-escaped and stripped of invalid XML 1.0 control characters.
- `lmms.Export` consumes only `*tracker.Plan`; it never parses MOD files.
- Track and element order is explicit and deterministic.
- This spec emits one placeholder track per MOD channel; `007` replaces placeholder tracks with sample-backed tracks.

## Behavior

### Package API

```go
package lmms

type ExportOptions struct {
    OutputPath  string
    SampleDir   string // unused until 007
    WAVRate     int    // unused until 007
    Interp      int    // 0 none, 1 linear, 2 sinc; default 1
    MaxXMLBytes int    // 0 means 512 MiB
    Overwrite   bool
    SourceName  string // unused until 007
}

func Export(plan *tracker.Plan, opts ExportOptions) error
```

`Export` defaults: `Interp` is used as given by the caller (CLI default `1`); `MaxXMLBytes <= 0` means `512 << 20`; when `OutputPath` is empty the function returns an error.

### XML writer

```go
package lmms

type Writer struct {
    // unexported buffered writer, byte count, and max limit
}

func NewWriter(path string, maxBytes int) (*Writer, error)
func (w *Writer) Declaration() error
func (w *Writer) Doctype() error
func (w *Writer) OpenTag(name string) error
func (w *Writer) Attr(name, value string) error
func (w *Writer) AttrInt(name string, value int) error
func (w *Writer) AttrFloat(name string, value float64, decimals int) error
func (w *Writer) Text(value string) error
func (w *Writer) CloseTag() error
func (w *Writer) Close() error
```

Rules:

- `Declaration` writes `<?xml version="1.0" encoding="UTF-8"?>\n`.
- `Doctype` writes `<!DOCTYPE lmms-project>\n`.
- `Attr` writes ` name="escaped(value)"` in call order.
- Escaping covers `&`, `<`, `>`, `"`, and `'` (for example via `encoding/xml.EscapeText`).
- Invalid XML 1.0 characters (`0x00..0x08`, `0x0B`, `0x0C`, `0x0E..0x1F`) are removed before escaping; tab (`0x09`), line feed (`0x0A`), and carriage return (`0x0D`) are left to the standard XML escaper.
- `AttrFloat` uses `.` as decimal separator, rounds to `decimals` digits, trims trailing zeros and a trailing `.`, and never writes `-0` (write `0`).
- Empty elements close as self-closing `<name .../>`; elements with children close as `</name>`.
- No inter-element whitespace or indentation is written (only the newlines after declaration and doctype).
- `Close` flushes and returns any write error.
- If accumulated bytes exceed `maxBytes`, the writer records `E_XML_TOO_LARGE` and returns an error.

### Atomic `.mmp` writer

```go
func WriteAtomic(path string, data []byte) error
```

1. Create parent directories with `os.MkdirAll`.
2. Write to a temporary sibling file in the same directory (for example `<path>.tmp-<pid>`).
3. `Sync`, `Close`, then rename over `path`.
4. On any error, remove the temporary file and return the error.

`Export` renders the XML to a temporary file or buffer, then calls `WriteAtomic` on `OutputPath`.

### Schema 1.2 skeleton

Element and attribute order:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE lmms-project>
<lmms-project creator="mmpzify" creatorversion="1.2.2" version="1.0" type="song">
  <head bpm="125" timesig_numerator="4" timesig_denominator="4" mastervol="100" masterpitch="0"/>
  <song>
    <trackcontainer type="song">
      <track type="0" name="CH1" solo="0" muted="0">
        <instrumenttrack vol="100" pan="0" pitch="0" pitchrange="1" basenote="57" usemasterpitch="1">
          <instrument name="audiofileprocessor">
            <audiofileprocessor reversed="0" looped="0" amp="100" sframe="0" eframe="1" lframe="0" stutter="0" interp="1"/>
          </instrument>
        </instrumenttrack>
        <pattern type="1" name="CH1" pos="0" muted="0" steps="16"/>
      </track>
    </trackcontainer>
  </song>
</lmms-project>
```

Rules:

- `<head bpm>` is the first tempo point's `BPMLmms` formatted with at most 3 decimals and trailing zeros trimmed (`125.0` becomes `125`); when no tempo point exists, use `125`.
- `head` attributes are written in order: `bpm`, `timesig_numerator`, `timesig_denominator`, `mastervol`, `masterpitch`.
- For each channel `0..Channels-1` in ascending order, emit one placeholder track:
  - track attributes order: `type`, `name`, `solo`, `muted`; name is `CH<N>` (1-based).
  - `instrumenttrack` attributes order: `vol`, `pan`, `pitch`, `pitchrange`, `basenote`, `usemasterpitch` with values `100`, `0`, `0`, `1`, `57`, `1`.
  - `instrument` has attribute `name="audiofileprocessor"`.
  - `audiofileprocessor` attributes order: `reversed`, `looped`, `amp`, `sframe`, `eframe`, `lframe`, `stutter`, `interp` with values `0`, `0`, `100`, `0`, `1`, `0`, `0`, `<opts.Interp>`.
  - `pattern` attributes order: `type="1"`, `name` equal to the track name, `pos="0"`, `muted="0"`, `steps="16"`; the pattern is empty in this spec.
- `trackcontainer` has attribute `type="song"`.
- The pretty-printed block above is for readability only; actual output has no indentation/newlines between elements except after the declaration and doctype lines.

### CLI `convert`

```bash
mmpzify convert <file> [<file>...] [options]
```

Flags:

| Flag | Default | Meaning |
| --- | --- | --- |
| `--output`, `-o <path>` | `<input dir>/<stem>/<stem>.mmp` | Output path; must end with `.mmp` (case-insensitive) |
| `--overwrite` | off | Replace an existing output file |
| `--interp 0\|1\|2` | `1` | AFP interpolation mode |
| `--assume-channels N` | `0` | Override MOD channel count (1..32) |
| `--dxx-wrap` | off | Wrap `Dxx` on the last order |
| `--max-rows N` | `1000000` | Positive sequencer row limit |
| `--strict` | off | Promote warnings to errors |
| `--json` | off | Print JSON result on stdout |

Default output path when `--output` is omitted:

```text
stem   = strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
output = filepath.Join(filepath.Dir(input), stem, stem + ".mmp")
```

The default output creates the `<stem>/` folder beside the input and writes the `.mmp` inside it; sample WAVs for the default output also go directly in that folder (`007`).

Argument and path rules:

| Situation | Result |
| --- | --- |
| Missing input | `mmpzify: convert requires an input`, exit `2` |
| `--output` with more than one input | `mmpzify: --output requires a single input`, exit `2` (`014`) |
| Input is a directory | `mmpzify: directory inputs are not supported`, exit `2` |
| Unknown flag | `mmpzify: unknown argument: <arg>`, exit `2` |
| Missing or invalid flag value | `mmpzify: missing value for <flag>` or `mmpzify: invalid value for <flag>: <value>`, exit `2` |
| Output path does not end in `.mmp` (including `.mmpz`) | `mmpzify: E_BAD_FORMAT: output path must end with .mmp: <path>`, exit `2` |
| Output resolves to input path (absolute or symlink) | `mmpzify: E_OUTPUT_IS_INPUT: output resolves to the input file`, exit `2` |
| Output exists and `--overwrite` is off | `mmpzify: E_OUTPUT_EXISTS: output <path> already exists`, exit `5` |
| Input missing/unreadable | `mmpzify: <error>`, exit `3` |
| Parse/sequencing error diagnostic | diagnostics to stderr, exit `4` (`7` for safety-limit codes) |
| Write failure | `mmpzify: <error>`, exit `5` |
| Promoted warning under `--strict` | diagnostics to stderr, nothing written, exit `4` |

Execution order: parse with `mod.ParseFile` → build plan with `sequencer.Build` → collect export diagnostics → under `--strict`, fail before writing if any warning exists → write XML with `lmms.Export`.

Human success output (stdout):

```text
convert: wrote build/song.mmp (1234 bytes, schema 1.2)
instrument tracks: 4
```

`--json` output (stdout, one object):

```json
{"ok":true,"output":"build/song.mmp","schema":"1.2","bytes":1234,"warnings":[]}
```

- `warnings` contains diagnostic codes in emission order (`[]` when none, never `null`).
- Diagnostics always go to stderr even in `--json` mode.

## Acceptance

Unit tests:

- `mmpzify/internal/lmms/xml_test.go::TestEscapeAttribute`
- `mmpzify/internal/lmms/xml_test.go::TestDeterministicAttributeOrder`
- `mmpzify/internal/lmms/xml_test.go::TestInvalidControlCharsRemoved`
- `mmpzify/internal/lmms/xml_test.go::TestFloatFormatting`
- `mmpzify/internal/lmms/xml_test.go::TestXMLSizeLimit`
- `mmpzify/internal/lmms/xml_test.go::TestWriterDefaultLimit`
- `mmpzify/internal/lmms/xml_test.go::TestWriterElementShapes`
- `mmpzify/internal/lmms/atomic_test.go::TestNoPartialFile`
- `mmpzify/internal/lmms/atomic_test.go::TestWriteAtomicCreatesParent`
- `mmpzify/internal/lmms/schema12_test.go::TestRootAndHead`
- `mmpzify/internal/lmms/schema12_test.go::TestHeadBPMFormatting`
- `mmpzify/internal/lmms/schema12_test.go::TestChannelPlaceholderTracks`
- `mmpzify/internal/lmms/schema12_test.go::TestSkeletonDeterminism`
- `mmpzify/internal/lmms/schema12_test.go::TestSchema12InterpAttribute`
- `mmpzify/internal/lmms/export_test.go::TestExportRequiresOutputPath`

Integration tests:

- `mmpzify/internal/cli/convert_test.go::TestConvertDefaultOutputFolder`
- `mmpzify/internal/cli/convert_test.go::TestConvertOutputFlag`
- `mmpzify/internal/cli/convert_test.go::TestConvertRejectsNonMMP`
- `mmpzify/internal/cli/convert_test.go::TestConvertRejectsMMPZ`
- `mmpzify/internal/cli/convert_test.go::TestOutputIsInputRejected`
- `mmpzify/internal/cli/convert_test.go::TestOverwriteRequired`
- `mmpzify/internal/cli/convert_test.go::TestConvertJSON`
- `mmpzify/internal/cli/convert_test.go::TestConvertStrict`
- `mmpzify/internal/cli/convert_test.go::TestConvertUsageErrors`
- `mmpzify/internal/cli/convert_test.go::TestConvertMissingInputExitCode`
- `mmpzify/internal/cli/convert_test.go::TestConvertDirectoryInputRejected`
- `mmpzify/internal/cli/convert_test.go::TestConvertInterpOption`
- `mmpzify/internal/cli/convert_test.go::TestConvertAssumeChannelsAndDXXWrap`
- `mmpzify/internal/cli/convert_test.go::TestConvertMaxRowsLimit`
- `mmpzify/internal/cli/convert_test.go::TestConvertHumanSummary`
- `mmpzify/internal/cli/convert_test.go::TestConvertOverwriteSuccess`
- `mmpzify/internal/cli/convert_test.go::TestConvertParseErrorExitCode`
- `mmpzify/internal/cli/convert_test.go::TestConvertWriteFailureExitCode`
- `mmpzify/internal/cli/convert_test.go::TestConvertSafetyLimitExitCode`

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `E_XML_TOO_LARGE` | `TestXMLSizeLimit` |
| `E_BAD_FORMAT` | `TestConvertRejectsNonMMP`, `TestConvertRejectsMMPZ` |
| `E_OUTPUT_IS_INPUT` | `TestOutputIsInputRejected` |
| `E_OUTPUT_EXISTS` | `TestOverwriteRequired` |
| `E_ROW_LIMIT`, `E_INPUT_TOO_LARGE` | `TestConvertMaxRowsLimit`, `TestConvertSafetyLimitExitCode` |

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/one_sample.mod --output build/skeleton.mmp
# open build/skeleton.mmp in LMMS 1.2.2+ and confirm one track per channel
```

## Out of scope

- External WAV sample writing, instrument payloads, and pair-track layout (`007`).
- Notes, durations, and tempo automation (`008`).
- Pitch effects (`009`), volume/pan effects (`010`), offsets/retrigger/delay (`011`).
- Schema 1.3, `.mmpz`, embedded samples, and directory/output-directory batch conversion (out of v1 scope); positional multi-file conversion is added by `014`.
- Documentation (`012`).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 006.1 Implement the XML writer — escaping, invalid-character removal, deterministic attributes, float formatting, size limit; XML tests pass.
- [x] 006.2 Implement `WriteAtomic` — temp sibling write, rename, cleanup, no partial file; atomic test passes.
- [x] 006.3 Implement the schema 1.2 skeleton — root, head, trackcontainer, channel placeholder tracks, empty patterns; schema tests pass.
- [x] 006.4 Implement the `convert` pipeline and default output — parse/sequence/export wiring and default `<input dir>/<stem>/<stem>.mmp` folder; `TestConvertDefaultOutputFolder` passes.
- [x] 006.5 Implement output path validation and overwrite rules — `.mmp` extension check, `E_OUTPUT_IS_INPUT`, `E_OUTPUT_EXISTS`, `--overwrite`; path/overwrite tests pass.
- [x] 006.6 Implement remaining convert flags and usage validation — `--interp`, `--assume-channels`, `--dxx-wrap`, `--max-rows`, usage errors, exit-code mapping; flag/usage tests pass.
- [x] 006.7 Implement JSON result and strict mode — `--json` object with warnings array, `--strict` promotion before writes; JSON/strict tests pass.
