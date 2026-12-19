# 011 — Sample offsets, retrigger, and delay

- Status: `specified`
- Depends on: `010`

## Goal

A user can convert modules that use sample offsets, retrigger, and note delay and hear the same events in LMMS, with warnings when a safety limit is reached.

## Invariants

From [000-constitution.md](000-constitution.md):

- Sample offset `9xx` is `xx * 256` bytes.
- Default `max_sample_variants` is 64.
- A note duration is at least one tick.
- A new note on the same channel cuts the previous note.
- Warnings are non-fatal unless `--strict` is set.
- Common types come from `internal/tracker`.

Local invariants:

- A sample offset variant never mutates the original `tracker.Sample`.
- A variant is keyed by `(channel, sample, offset)` in `Plan.Variants`; the 64-variant limit counts distinct `(sample, offset)` pairs.
- Retrigger and delay produce explicit `NoteOn` events; they do not rewrite prior notes.
- A delayed note whose delay is at least the row speed is dropped with a warning.
- Offset variant WAV files and instrument tracks follow the naming rules of `007`.

## Behavior

### `9xx` — Sample offset

```text
offsetBytes = xx * 256
```

- `xx == 0`: no-op.
- If the cell has no note (`cell.Note == 0`), emit `W_SAMPLE_OFFSET_IGNORED` and apply no offset.
- Resolve the sample: the cell's instrument when nonzero, otherwise the channel's latched sample.
- If `offsetBytes >= len(sample.PCM)`, emit `W_SAMPLE_OFFSET_OOB` and drop the note entirely (no `NoteOn` event).
- Otherwise derive a variant:

```go
variant := original
variant.PCM = copy(original.PCM[offsetBytes:])
variant.Length = len(variant.PCM)
variant.Name = fmt.Sprintf("%s @%d", original.Name, offsetBytes)
```

- Loop adjustment:
  - If the original has `LoopEnabled` and `LoopStart < offsetBytes`: disable the loop (`LoopEnabled=false`, `LoopStart=0`, `LoopLength=0`) and emit `W_OFFSET_LOOP_DISABLED`.
  - If the original has `LoopEnabled` and `LoopStart >= offsetBytes`: `variant.LoopStart = original.LoopStart - offsetBytes` (keep `LoopLength`).
- Variant names use the byte offset value, not the `xx` value.

### Variants, limit, and layout

- Distinct `(sample, offsetBytes)` variants are counted for the limit: `opts.MaxSampleVariants` when positive, otherwise `64` (`sequencer.Options.MaxSampleVariants`).
- If adding a new distinct variant would exceed the limit: emit `W_SAMPLE_VARIANT_LIMIT`, ignore the offset, and let the note play without an offset (`offset = 0`).
- The plan stores one `SampleVariant` per used `(channel, sample, offsetBytes)` in `Plan.Variants`, sorted by `(channel, sample, offset)`.
- The note event records `Event.Offset = offsetBytes` when a variant is used (0 otherwise).
- `UsedPairs` entries include the same `Offset`.
- Instrument pool and tracks for offset variants follow `007`:
  - instrument dedup key `(sample, offset)`;
  - WAV file `<SourceName>_S%02d_@<offset>.wav`;
  - track names include ` @<offset>` when the channel uses multiple sample keys;
  - variant loop mapping and WAV encoding use the variant sample data.
- The original `Project.Samples[index]` is never modified.

### `E9x` — Retrigger

- Applies to the row's note on the channel.
- `x = param & 0x0F`.
- `x == 0`: no-op.
- `x >= speed`: emit `W_RETRIGGER_OUT_OF_ROW` and do not retrigger.
- Otherwise, for each tick `t = x, 2x, 3x, ...` while `t < speed`:
  - append a copy of the row's base `NoteOn` event with:
    - `Tick = rowTick + floor(t * rowTicks / speed)`;
    - `Volume = float64(state.volume)`;
    - `Cut = false`, `CutTick = 0`;
    - `DetunePoints = nil`;
    - `Duration = 0` (recomputed by the duration pass).
  - `Sample`, `Period`, `Key`, `Detune`, `Offset`, `Pan`, `SampleVolume` are copied from the base event.
- The retrigger event cuts the previous note at the retrigger tick and is itself cut by the next retrigger/note.
- Retrigger state resets at each row.

### `EDx` — Note delay

- `x = param & 0x0F`.
- `x == 0`: immediate note at `rowTick`.
- `x >= speed`: drop the note (no `NoteOn` event) and emit `W_NOTE_DELAY_DROPPED`.
- Otherwise the note's `Tick` becomes `rowTick + floor(x * rowTicks / speed)`.
- Note key, sample, period, volume, and pan are unchanged.
- The delayed note does not change the row's global start tick or tempo points.
- Pitch/volume/pan effect points for the row still use `rowTick` as their base.

### Effect ordering

- `9xx` is evaluated before creating the `NoteOn` event for the cell so the event records the resolved offset (or 0 when ignored/limited).
- `EDx` determines the tick used by the `NoteOn` event; `E9x` copies the resulting event at retrigger ticks.
- `EDx` (`x == 0`) and `E9x` (`x == 0`) are no-ops.

### XML impact

- Retrigger and delay produce ordinary `<note>` elements with their resulting `pos` and `len` values.
- Offset variants produce separate track(s) with their own AFP `<audiofileprocessor src="...">` pointing at the `_@<offset>` WAV.
- Example of retrigger notes (row starts at tick 0, speed 6, `E92`):

```xml
<note key="57" vol="100" pan="0" len="4" pos="0"/>
<note key="57" vol="100" pan="0" len="4" pos="4"/>
<note key="57" vol="100" pan="0" len="4" pos="8"/>
```

### CLI output

Human `convert` output adds:

```text
sample variants: 3 (limit 64)
```

Under `--json`, diagnostics still appear in the `warnings` array; the JSON shape is unchanged from `006`.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `W_SAMPLE_OFFSET_IGNORED` | WARNING | `9xx` on a cell without a note |
| `W_SAMPLE_OFFSET_OOB` | WARNING | `offsetBytes >= len(sample.PCM)`; note dropped |
| `W_OFFSET_LOOP_DISABLED` | WARNING | variant offset starts after the original loop start |
| `W_SAMPLE_VARIANT_LIMIT` | WARNING | distinct variant limit reached; offset ignored |
| `W_RETRIGGER_OUT_OF_ROW` | WARNING | `E9x` with `x >= speed` |
| `W_NOTE_DELAY_DROPPED` | WARNING | `EDx` with `x >= speed` |

## Acceptance

Unit tests:

- `mmpzify/internal/sequencer/offset_test.go::TestOffsetZeroNoop`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetIgnoredWithoutNote`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetVariantPCM`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetVariantName`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetOOB`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetLoopAdjust`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetLoopDisabled`
- `mmpzify/internal/sequencer/offset_test.go::TestVariantLimit`
- `mmpzify/internal/sequencer/retrigger_test.go::TestRetriggerEveryX`
- `mmpzify/internal/sequencer/retrigger_test.go::TestRetriggerCopiesState`
- `mmpzify/internal/sequencer/retrigger_test.go::TestRetriggerZeroNoop`
- `mmpzify/internal/sequencer/retrigger_test.go::TestRetriggerGESpeedWarning`
- `mmpzify/internal/sequencer/delay_test.go::TestDelayShiftsTick`
- `mmpzify/internal/sequencer/delay_test.go::TestDelayGESpeedDropped`
- `mmpzify/internal/sequencer/delay_test.go::TestDelayZeroImmediate`
- `mmpzify/internal/lmms/layout_test.go::TestOffsetVariantTrackAndWAVNames`

Integration tests:

- `mmpzify/internal/cli/offsets_test.go::TestOffsetProjectTracks`
- `mmpzify/internal/cli/offsets_test.go::TestConvertSampleVariantsSummary`
- `mmpzify/internal/cli/offsets_test.go::TestRetriggerProject`
- `mmpzify/internal/cli/offsets_test.go::TestDelayProject`

Fixtures:

- `testdata/mod/offsets.mod` — exercises `9xx`, `E9x`, and `EDx`.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_SAMPLE_OFFSET_IGNORED` | `TestOffsetIgnoredWithoutNote` |
| `W_SAMPLE_OFFSET_OOB` | `TestOffsetOOB` |
| `W_OFFSET_LOOP_DISABLED` | `TestOffsetLoopDisabled` |
| `W_SAMPLE_VARIANT_LIMIT` | `TestVariantLimit` |
| `W_RETRIGGER_OUT_OF_ROW` | `TestRetriggerGESpeedWarning` |
| `W_NOTE_DELAY_DROPPED` | `TestDelayGESpeedDropped` |

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/offsets.mod --output build/offsets.mmp
# open build/offsets.mmp in LMMS and play; confirm offset track and retrigger timing
```

## Out of scope

- Schema 1.3 and `.mmpz` (out of v1 scope).
- Changing sample data in place (invert loop `EFx` stays no-op from `009`).
- Batch conversion, documentation (`012`).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] 011.1 Implement `9xx` sample offset variants — trimming, length/name update, loop adjustment, out-of-bounds drop; offset tests pass.
- [ ] 011.2 Implement variant limit and dedup — 64-variant cap, dedup by `(sample, offset)`, limit warning; limit tests pass.
- [ ] 011.3 Implement variant track/WAV layout and CLI summary — offset track names, `_@<offset>` WAV suffix, `sample variants` line; layout and CLI summary tests pass.
- [ ] 011.4 Implement `E9x` retrigger — per-tick copies, row reset, out-of-row warning; retrigger tests pass.
- [ ] 011.5 Implement `EDx` note delay — shifted ticks, dropped delay, zero-delay immediate; delay tests pass.
- [ ] 011.6 Wire offsets/retrigger/delay into `convert` — CLI offset/retrigger/delay integration tests pass and LMMS checkpoint verified.
