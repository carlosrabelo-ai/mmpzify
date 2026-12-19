# 007 — Samples and instrument tracks

- Status: `done`
- Depends on: `006`

## Goal

A user can open a converted `.mmp` in LMMS, find an AudioFileProcessor instrument track for each used channel/sample pair, and hear the corresponding external WAV sample with its loop and tuning applied.

## Invariants

From [000-constitution.md](000-constitution.md):

- External sample data is 16-bit little-endian PCM WAV.
- Samples are stored as `tracker.Sample` with `PCM`, `BitDepth`, `Channels`, `Rate`, and loop frames.
- One AudioFileProcessor instrument track exists per used `(channel, sample, offset)` pair with a non-empty sample, ordered by `(channel, sample, offset)`.
- Sample edits never modify the source MOD file.
- Output is deterministic for the same input, options, and output paths.

Local invariants:

- External is the only sample mode in v1; `--samples` and embedded data are out of scope.
- `Sample.Rate` is `8287`; `--wav-rate` overrides only the WAV `fmt ` sample rate and does not change note keys or `basenote`.
- Every instrument track declares `basenote="57"`.
- Loop points stay inside the trimmed sample.
- No track is created for an unused sample or a zero-length sample.
- Spec `006` emitted one placeholder track per channel; this spec **supersedes** that layout for `convert`.

## Behavior

### WAV writer

```go
package wav

// Encode returns a mono/stereo 16-bit PCM WAV for a tracker sample.
func Encode(sample tracker.Sample, rateOverride int) ([]byte, error)

// Write writes a 16-bit PCM WAV file.
func Write(path string, sample tracker.Sample, rateOverride int) error
```

WAV byte layout (all little-endian):

```text
RIFF <u32 file_size-8> WAVE
fmt  <u32 16> <u16 1> <u16 channels> <u32 rate>
     <u32 rate*channels*2> <u16 channels*2> <u16 16>
data <u32 data_size> <int16 interleaved samples>
```

- `rate = sample.Rate` unless `rateOverride > 0`, in which case `rate = rateOverride`.
- `file_size - 8 = 36 + data_size`; `data_size = frames * channels * 2`.
- 8-bit input: `s16 = int16(int8(b)) << 8`.
- 16-bit input: copy little-endian `int16` values unchanged.
- Supported bit depths: 8 and 16; supported channel counts: 1 and 2. Anything else returns an error.
- `Write` writes the encoded bytes with mode `0644`.

### External sample files

- Default sample directory:
  - when `--output` is omitted, the default output folder `<input dir>/<stem>/` (WAVs sit directly beside `<stem>.mmp`);
  - when `--output` is given, `strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".samples"`.
- `--sample-dir <dir>` overrides the directory in both cases.
- `SourceName` is the input file basename without extension; if `ExportOptions.SourceName` is empty, use the output basename without extension.
- WAV file name:

```text
<SourceName>_S%02d[ _@<offsetBytes> ].wav
```

  Example: default `testdata/mod/one_sample.mod` conversion writes `testdata/mod/one_sample/one_sample.mmp` and `testdata/mod/one_sample/one_sample_S01.wav`; explicit `--output build/one.mmp` writes `build/one.mmp` and `build/one.samples/one_sample_S01.wav`.
- The XML `src` attribute is the absolute path (`filepath.Abs` of the WAV path), with no `local:` prefix in schema 1.2.
- The sample directory is created with `os.MkdirAll(dir, 0755)` before writing WAV files.
- Each distinct `(sample, offset)` variant can be written once per export even if used by multiple channels.
- Before writing, if a target WAV file exists and `--overwrite` is off, the export fails with `E_OUTPUT_EXISTS` (exit `5`) and writes nothing.

### Loop mapping

For a used sample:

1. If `LoopEnabled`, trim `PCM` to `(LoopStart + LoopLength) * frameBytes`, where `frameBytes = Channels * (BitDepth / 8)`.
2. `frames = len(PCM) / frameBytes`.
3. If `!LoopEnabled` or `frames == 0`: `looped = 0`, `lframe = 0`.
4. Otherwise: `looped = 1`, `sframe = 0`, `eframe = 1`, and:
   - `lframe = 0` when `LoopStart == 0`;
   - `lframe = 0.999999` when `LoopStart == frames`;
   - `lframe = LoopStart / max(1, frames - 1)` otherwise (schema 1.2 denominator).

`lframe` is formatted with at most 6 decimals and trailing zeros trimmed.

### Instrument and track allocation

Instrument pool:

- Iterate `plan.UsedPairs`, skipping entries with `Sample <= 0`, `Sample >= len(Project.Samples)`, or out-of-range indices.
- In this spec `Offset` is always `0`; offset-aware sample variants are added by `011`.
- If the resolved sample's `Length == 0` (empty PCM), emit `W_EMPTY_SAMPLE` once per `(sample, offset)` and skip the instrument.
- Deduplicate instruments by `(sample, offset)`. Instrument name: `S%02d`, plus ` @%d` when `offset > 0` (sanitized like track names).

Instrument tracks:

- For each channel `0..Channels-1`, collect the distinct `(sample, offset)` keys referenced by `EventNoteOn` events on that channel for which a non-empty instrument exists.
- Sort keys by `(sample, offset)`.
- If the channel has no keys, emit no track for that channel.
- For each key, emit one `<track type="0">` in order `(channel, sample, offset)`:
  - Track name:
    - `Channel <N>` (1-based) when the channel has exactly one key;
    - `Channel <N> · S%02d` when the channel has multiple keys, plus ` @<offsetBytes>` when `offset > 0`.
  - Sanitize names: replace bytes `< 0x20` and `0x7F` with a space, collapse whitespace runs to single spaces, trim, truncate to 64 Unicode runes.
- A note on an empty sample is not placed on a track; emit `W_NOTE_EMPTY_SAMPLE` once per `(channel, sample, offset)` pair skipped.
- If a non-empty sample `EventNoteOn` has no matching track or instrument, `Export` fails with `E_INTERNAL_TRACK_MISSING` (exit `5`).

### AFP XML (external)

Each track contains:

```xml
<instrumenttrack vol="100" pan="0" pitch="0" pitchrange="1" basenote="57" usemasterpitch="1">
  <instrument name="audiofileprocessor">
    <audiofileprocessor src="/abs/path/to/song_S01.wav"
                       reversed="0" looped="1" amp="100"
                       sframe="0" eframe="1" lframe="0.125"
                       stutter="0" interp="1"/>
  </instrument>
</instrumenttrack>
<pattern type="1" name="Channel 1" pos="0" muted="0" steps="16"/>
```

- Attribute order for `audiofileprocessor`: `src`, `reversed`, `looped`, `amp`, `sframe`, `eframe`, `lframe`, `stutter`, `interp`.
- `interp` is `opts.Interp` (`0` none, `1` linear, `2` sinc).
- The pattern is empty in this spec; notes are added in `008`.

### CLI additions

Additional `convert` flags:

| Flag | Default | Meaning |
| --- | --- | --- |
| `--sample-dir <dir>` | default output folder, or `<output stem>.samples` with `--output` | External WAV directory |
| `--wav-rate <hz>` | `0` | Override WAV sample rate; `0` uses the sample rate; negative values exit `2` |

Human success output adds one line:

```text
convert: wrote build/one.mmp (1234 bytes, schema 1.2)
instruments: 1 external -> build/one.samples
instrument tracks: 1
```

`--json` keeps the schema from `006`.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `W_EMPTY_SAMPLE` | WARNING | used pair resolves to a zero-length sample |
| `W_NOTE_EMPTY_SAMPLE` | WARNING | note-on skipped because its sample is empty |
| `E_INTERNAL_TRACK_MISSING` | ERROR | non-empty sample note has no track/instrument |

## Acceptance

Unit tests:

- `mmpzify/internal/wav/wav_test.go::TestRIFFHeader`
- `mmpzify/internal/wav/wav_test.go::TestPCM8To16`
- `mmpzify/internal/wav/wav_test.go::TestStereoLayout`
- `mmpzify/internal/wav/wav_test.go::TestRateOverride`
- `mmpzify/internal/wav/wav_test.go::TestWAVUnsupportedInput`
- `mmpzify/internal/wav/wav_test.go::TestWriteFile`
- `mmpzify/internal/lmms/loop_test.go::TestLFrameSchema12`
- `mmpzify/internal/lmms/loop_test.go::TestLFrameFormatting`
- `mmpzify/internal/lmms/loop_test.go::TestTrimToLoopEnd`
- `mmpzify/internal/lmms/loop_test.go::TestLoopEdgeCases`
- `mmpzify/internal/lmms/track_test.go::TestAFPAttributes`
- `mmpzify/internal/lmms/track_test.go::TestInterpAttribute`
- `mmpzify/internal/lmms/track_test.go::TestAbsoluteSrcPath`
- `mmpzify/internal/lmms/track_test.go::TestTrackNameSanitized`
- `mmpzify/internal/lmms/track_test.go::TestUnusedSamplesSkipped`
- `mmpzify/internal/lmms/track_test.go::TestEmptySampleWarning`
- `mmpzify/internal/lmms/track_test.go::TestEmptySampleNotesSkipped`
- `mmpzify/internal/lmms/track_test.go::TestMissingTrackError`
- `mmpzify/internal/lmms/track_test.go::TestSharedInstrumentDedup`
- `mmpzify/internal/lmms/layout_test.go::TestTrackOrderByChannelSample`
- `mmpzify/internal/lmms/layout_test.go::TestSingleSampleTrackName`
- `mmpzify/internal/lmms/layout_test.go::TestMultiSampleTrackName`

Integration tests:

- `mmpzify/internal/cli/samples_test.go::TestExternalWAVFilesExist`
- `mmpzify/internal/cli/samples_test.go::TestDefaultSampleDir`
- `mmpzify/internal/cli/samples_test.go::TestSampleDirOption`
- `mmpzify/internal/cli/samples_test.go::TestWAVRateOption`
- `mmpzify/internal/cli/samples_test.go::TestOverwriteWAVFiles`
- `mmpzify/internal/cli/samples_test.go::TestWAVWrittenOncePerVariant`
- `mmpzify/internal/cli/samples_test.go::TestConvertInstrumentSummary`
- `mmpzify/internal/cli/empty_sample_test.go::TestConvertEmptySampleNote`

Fixtures:

- `testdata/mod/one_sample.mod` — one non-empty sample.
- `testdata/mod/empty_sample_note.mod` — sample 1 non-empty; sample 2 length 0; pattern plays sample 2 on channel 0 and sample 1 on channel 1.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_EMPTY_SAMPLE` | `TestEmptySampleWarning` |
| `W_NOTE_EMPTY_SAMPLE` | `TestEmptySampleNotesSkipped`, `TestConvertEmptySampleNote` |
| `E_INTERNAL_TRACK_MISSING` | `TestMissingTrackError` |

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/one_sample.mod --output build/samples.mmp
# open build/samples.mmp in LMMS; select Channel 1 and press a key to hear the sample
```

## Out of scope

- Note streams, durations, and tempo automation (`008`).
- Pitch effects (`009`), volume/pan effects (`010`).
- Sample offsets, retrigger, and delay (`011`).
- Embedded samples, relative `local:` paths, and schema 1.3 (out of v1 scope).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 007.1 Implement the WAV writer — RIFF/fmt/data headers, 8→16-bit conversion, mono/stereo, rate override; WAV tests pass.
- [x] 007.2 Implement loop trimming and `lframe` mapping — trim to loop end, edge cases, 6-decimal formatting; loop tests pass.
- [x] 007.3 Implement the instrument pool and AFP external XML — dedup by `(sample, offset)`, absolute `src`, basenote 57, interp; track tests pass.
- [x] 007.4 Implement instrument track allocation — per `(channel, sample, offset)` tracks, naming/sanitization, sorted order, empty-sample skips; layout tests pass.
- [x] 007.5 Wire WAV writing and `--sample-dir` into `convert` — external sample files written next to the output and CLI summary line added; sample-name integration tests pass.
- [x] 007.6 Wire `--wav-rate` and overwrite checks — rate override, existing-WAV overwrite rule, pipeline overwrite check; rate/overwrite CLI tests pass.
- [x] 007.7 Integrate empty-sample conversion end-to-end — `W_EMPTY_SAMPLE`/`W_NOTE_EMPTY_SAMPLE` diagnostics and exit `0` with the empty-sample fixture; `TestConvertEmptySampleNote` passes.
