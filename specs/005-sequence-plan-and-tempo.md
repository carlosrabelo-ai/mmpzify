# 005 — Sequence plan and tempo

- Status: `specified`
- Depends on: `004`

## Goal

A user can run `mmpzify plan <file.mod>` and see the flattened order, tempo points, and per-channel note events in LMMS ticks.

## Invariants

From [000-constitution.md](000-constitution.md):

- `bpm_lmms = 6 * bpm_mod / speed`, clamped to `10..999`.
- One normal MOD row occupies 12 LMMS ticks; `TicksPerBeat = 48`, `TicksPerBar = 192`.
- `pitch_semitones = 12 * log2(ReferencePeriod / period)`.
- `KeyOffset = 57`, `MaxDetuning = 60`.
- Channels are monophonic.
- `MaxRows` default is 1,000,000 and prevents unbounded order loops.
- Events have non-negative ticks and are ordered by tick within a channel.
- Common types come from `internal/tracker` and `internal/diag`.

Local invariants:

- The sequencer is the only package that knows both structural and temporal data.
- The exporter consumes only `tracker.Plan`, never format-specific patterns.
- Tempo points are strictly increasing by tick; the first point is always at tick 0 when at least one row plays.
- A note duration is at least one tick.
- `UsedPairs` contains resolved sample indices (`1..31`), never 0, sorted by `(channel, sample, offset)` and deduplicated.
- A `Bxx`/`Dxx` jump that revisits an already-played `(order, row)` stops the song with `W_SONG_LOOP`.

## Behavior

### API

```go
package sequencer

type Options struct {
    MaxRows           int // 0 means 1_000_000
    DXXWrap           bool
    MaxSampleVariants int // 0 means 64; used by sample offsets in 011
}

func Build(project *tracker.Project, opts Options) (*tracker.Plan, []diag.Diagnostic)
```

`Build` returns a plan even when warnings exist. If any diagnostic has severity `Error`, the returned plan contains no events and `Build` returns the diagnostics.

### Timing

```text
MOD tick  = 2500 / bpm_mod              ms
MOD row   = speed * 2500 / bpm_mod      ms
LMMS tick = 60000 / (bpm_lmms * 48)     ms
LMMS row  = 12 LMMS ticks

bpm_lmms = 6 * bpm_mod / speed
```

- Defaults: `bpm_mod = 125`, `speed = 6`, giving `bpm_lmms = 125`.
- `bpm_lmms` is clamped to `10..999`; a clamp emits `W_BPM_CLAMPED`.
- Normal row length is 12 LMMS ticks. `EEx` row delay makes the row occupy `12 * (x + 1)` LMMS ticks.
- A MOD tick `t` within a row (0-based, `0 <= t < speed`) maps to LMMS tick `rowTick + floor(t * rowTicks / speed)`, where `rowTicks` is the row's length in LMMS ticks.
- `TotalTicks` is the sum of played row lengths, rounded up to the next multiple of 192; it is `0` when no row is played.

### Order simulation

The sequencer maintains `orderIndex`, `row` (0..63), `globalRow`, and per-channel loop state.

| Effect | Action |
| --- | --- |
| `Bxx` | `nextOrder = xx`, `nextRow = 0` |
| `Dxx` | `nextOrder = orderIndex + 1`, `nextRow = (xx>>4)*10 + (xx&0x0F)` |
| `Bxx` + `Dxx` same row | `Bxx` selects order, `Dxx` selects row |
| `E60` | mark loop start row for that channel |
| `E6x` (`x > 0`) | jump back to the marked row until `x` jumps occurred on that channel |
| `EEx` | repeat the row `x + 1` times (row length `12 * (x + 1)`) without retriggering notes |
| `Fxx` | `xx == 0`: no-op; `xx < 0x20`: speed; `xx >= 0x20`: BPM |

Rules:

- Scan channels in ascending channel order. For `Bxx`/`Dxx`, the first `Bxx` and first `Dxx` found on the row are used.
- More than one `Bxx` or more than one `Dxx` on the same row emits `W_MULTIPLE_JUMPS` once for the row.
- The first `Fxx` found on a row is used; `F00` emits `W_F00` and changes nothing.
- `orders[current] == 0xFF` stops the song normally.
- `orders[current] == 0xFE` advances to the next order with row 0 and emits `W_BAD_ORDER_ENTRY`.
- `orders[current] >= len(Project.Patterns)` stops the song with `W_ORDER_OOB`.
- If `Dxx` row is greater than 63, clamp it to 63 and emit `W_BAD_BREAK_ROW`.
- `Dxx` on the last order stops the song with `W_ORDER_OOB` unless `opts.DXXWrap` is true, in which case `nextOrder = 0`.
- Any jump target order outside `0..SongLength-1` stops the song with `W_ORDER_OOB`.
- `E60` sets the channel loop start only when it differs from the current row; `E6x` jumps only when a loop start is marked and the channel's jump count is less than `x`.
- Position jumps (`Bxx`/`Dxx`/combined) take precedence over `E60`/`E6x`; loop effects are evaluated only on rows with no `Bxx` or `Dxx`.
- `EEx` row delay: the first `EEx` cell found in ascending channel order determines the row's delay (`x + 1`); multiple `EEx` cells on one row use that first value.
- Loop state resets for all channels when the order index changes.
- Before executing a `Bxx`/`Dxx`/combined jump (not `E6x`), check `visited[(nextOrder, nextRow)]`: if already played, do not jump, stop the song normally and emit `W_SONG_LOOP`.
- Every played row records `visited[(orderIndex, row)] = true`.
- If `globalRow >= MaxRows` before playing a row, abort with `E_ROW_LIMIT`.

### Tempo points

- At each played row start, apply that row's `Fxx` (if any) to `(bpm, speed)` before sequencing the row's notes and effects.
- If `(bpm, speed)` differs from the previously emitted point (or this is the first row), append a `TempoPoint{Tick, BPM, Speed, BPMLmms}` at the row's tick.
- `BPMLmms` is the clamped `6 * BPM / Speed`.
- A BPM clamp emits `W_BPM_CLAMPED` at the row where the clamped point is emitted.
- Tempo points are strictly increasing by tick.

### Channel state and events

```go
type channelState struct {
    index        int
    sample       int
    period       int
    volume       int
    pan          int
    noteActive   bool
    noteStart    int
    noteKey      int
    noteDetune   float64
    effectMemory map[string]int
    targetPeriod int
    vibratoPos   int
    vibratoSpeed int
    vibratoDepth int
    tremoloPos   int
    tremoloSpeed int
    tremoloDepth int
    detuneOffset float64
    loopStartRow int
    loopCount    int
}
```

Initial state per channel: `sample = 0`, `period = 0`, `volume = 64`, `pan = 0`, `noteActive = false`, `detuneOffset = 0`, `effectMemory = {}`.

Row processing per channel, in channel order:

1. If `cell.Instrument != 0`: latch `state.sample = cell.Instrument`; if `cell.Note == 0`, set `state.volume = 64`.
2. If `cell.Effect == 0xE && cell.Param>>4 == 0x5` (`E5x`), update `state.detuneOffset` from the resolved sample before creating a note (formula in `009`).
3. If `cell.Note != 0`, create a `NoteOn` event at the row tick, except when an effect-specific rule in `009` suppresses retriggering (`3xx`/`5xx` without a new instrument on an active note):
   - Resolve `sample`: use `cell.Instrument` when nonzero, otherwise `state.sample`. If the resolved index is `0` or outside `1..31`, emit `W_NOTE_WITHOUT_SAMPLE` and skip the note.
   - Resolve `period`: use `cell.Note`; if `0`, reuse `state.period`. If still `0`, emit `W_NOTE_WITHOUT_PERIOD` and skip the note.
   - Compute `key_raw = KeyOffset + 12*log2(ReferencePeriod/period) + state.detuneOffset`, `key = clamp(round(key_raw), 0, 127)`, `detune = key_raw - key`; clamp `detune` to `±60` with `W_DETUNE_CLAMPED`.
   - Update `state.sample`, `state.period`, `state.noteActive = true`, `state.noteKey`, `state.noteDetune`.
   - Emit `Event{Kind: EventNoteOn, Tick: rowTick, Channel: ch, Sample: sample, Offset: 0, Period: period, Key: key, Detune: detune, Volume: float64(state.volume), Pan: state.pan, SampleVolume: float64(Project.Samples[sample].Volume), SourcePattern: patternIndex, SourceRow: row}`.
   - Add `Pair{Channel: ch, Sample: sample, Offset: 0}` to the used-pair set.
4. `Cxx` (`cell.Effect == 0xC`): clamp `xx` to `0..64` (`W_VOLUME_CLAMPED` when `xx > 64`), set `state.volume`, append `Event{Kind: EventSetVolume, Tick: rowTick, Channel: ch, Volume: float64(volume)}` at the row tick.
5. `8xx` (`cell.Effect == 0x8`): set `state.pan = panLMMS(xx)` where `panLMMS(v) = clamp(round((v-128)*100/127), -100, 100)`, and append `Event{Kind: EventSetPan, Tick: rowTick, Channel: ch, Pan: state.pan}` at the row tick.
6. Effects implemented in `009`, `010`, and `011` run after the base note/volume/pan handling for the cell, except `E5x` which runs before note creation as noted above.

Note ordering and durations:

- Events in a channel are appended in row-processing order; ticks are non-decreasing and within one tick `NoteOn` precedes `SetVolume` and `SetPan`.
- After all rows are processed, for every `EventNoteOn`, set `Duration = end - Tick`, where `end` is the tick of the next `EventNoteOn` on the same channel, or `TotalTicks` when none follows; minimum is `1`.
- A new note or retrigger on the same channel therefore cuts the previous note at the same tick.
- Late note shifting (`EDx`) and retrigger (`E9x`) are defined in `011`.
- Empty samples (`Sample.Length == 0`) still produce `NoteOn` events and `UsedPairs` here; the exporter in `007` skips them with warnings.

### `plan` CLI

```bash
mmpzify plan <file> [--json] [--strict] [--assume-channels N] [--dxx-wrap] [--max-rows N]
```

Flags:

| Flag | Meaning |
| --- | --- |
| `--json` | Print plan JSON to stdout |
| `--strict` | Promote warnings to errors |
| `--assume-channels N` | Override MOD channel count (1..32) |
| `--dxx-wrap` | Wrap `Dxx` on the last order to order 0 |
| `--max-rows N` | Positive row safety limit override |

Usage errors (exit `2`, stderr):

```text
mmpzify: unknown argument: <arg>
mmpzify: missing value for <flag>
mmpzify: invalid value for <flag>: <value>
mmpzify: plan accepts one file
mmpzify: plan requires a file
```

Human output:

```text
mmpzify plan: song.mod
format: mod
rows: 16 ticks: 192 bars: 1
tempo:
  tick 0 bpm 125 speed 6 bpm_lmms 125.0
  tick 768 bpm 150 speed 6 bpm_lmms 150.0
channels:
  CH1 events 2 notes 1
    tick 0 NOTE_ON sample=1 period=428 duration=192
    tick 24 SET_VOLUME value=48
```

- `rows = TotalTicks / 12`, `bars = TotalTicks / 192`.
- `bpm_lmms` prints with one decimal.
- Channels are printed `CH1`, `CH2`, ... for every channel `0..Channels-1`.
- Event lines print `NOTE_ON` with `sample`, `period`, `duration`; `SET_VOLUME` with `value` (trimmed decimal); `SET_PAN` with `value` (integer).
- Diagnostics print to stderr as `mmpzify: <CODE>: <message>`; parse/sequencing errors exit `4` (or `7` for `E_ROW_LIMIT`).

`--json` shape:

```json
{
  "format": "mod",
  "rows": 16,
  "ticks": 192,
  "bars": 1,
  "tempo": [{"tick": 0, "bpm": 125, "speed": 6, "bpm_lmms": 125}],
  "channels": [
    {
      "index": 1,
      "events": 2,
      "notes": 1,
      "items": [
        {"kind": "NOTE_ON", "tick": 0, "sample": 1, "period": 428, "duration": 192},
        {"kind": "SET_VOLUME", "tick": 24, "value": 48}
      ]
    }
  ]
}
```

- Channel `index` is 1-based.
- Item fields are included when nonzero (`sample`, `period`, `duration`, `value`, `pan`).

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `W_BPM_CLAMPED` | WARNING | `6*bpm/speed` outside `10..999` |
| `W_ORDER_OOB` | WARNING | order entry or jump target outside bounds |
| `W_BAD_ORDER_ENTRY` | WARNING | order entry is `0xFE` |
| `W_MULTIPLE_JUMPS` | WARNING | more than one `Bxx` or `Dxx` on one row |
| `W_BAD_BREAK_ROW` | WARNING | `Dxx` row > 63 |
| `W_SONG_LOOP` | WARNING | position jump revisits a played `(order, row)` |
| `W_F00` | WARNING | `F00` effect row |
| `W_NOTE_WITHOUT_SAMPLE` | WARNING | note has no resolved sample |
| `W_NOTE_WITHOUT_PERIOD` | WARNING | note has no period and no previous period |
| `W_DETUNE_CLAMPED` | WARNING | pitch raw value maps outside `±60` detune |
| `E_ROW_LIMIT` | ERROR | `MaxRows` exceeded |

## Acceptance

Unit tests:

- `mmpzify/internal/sequencer/order_test.go::TestOrderRepeat`
- `mmpzify/internal/sequencer/order_test.go::TestPositionJump`
- `mmpzify/internal/sequencer/order_test.go::TestPatternBreakBCD`
- `mmpzify/internal/sequencer/order_test.go::TestBreakAndJumpSameRow`
- `mmpzify/internal/sequencer/order_test.go::TestOrderEndMarker`
- `mmpzify/internal/sequencer/order_test.go::TestOrderSkipMarker`
- `mmpzify/internal/sequencer/order_test.go::TestMultipleJumpsWarning`
- `mmpzify/internal/sequencer/order_test.go::TestBadBreakRowWarning`
- `mmpzify/internal/sequencer/order_test.go::TestDXXWrap`
- `mmpzify/internal/sequencer/order_test.go::TestOrderOutOfBounds`
- `mmpzify/internal/sequencer/order_test.go::TestBxxSongLoopStopsOnce`
- `mmpzify/internal/sequencer/order_test.go::TestJumpPrecedenceOverLoop`
- `mmpzify/internal/sequencer/loop_test.go::TestE60E62Loop`
- `mmpzify/internal/sequencer/loop_test.go::TestLoopStateResetsPerOrder`
- `mmpzify/internal/sequencer/row_test.go::TestEE2ExtendsRow`
- `mmpzify/internal/sequencer/row_test.go::TestFirstEExWins`
- `mmpzify/internal/sequencer/tempo_test.go::TestDefaultBPM`
- `mmpzify/internal/sequencer/tempo_test.go::TestFXXSpeedAndBPM`
- `mmpzify/internal/sequencer/tempo_test.go::TestBPMClamp`
- `mmpzify/internal/sequencer/tempo_test.go::TestTempoPointsSorted`
- `mmpzify/internal/sequencer/tempo_test.go::TestF00NoopWarning`
- `mmpzify/internal/sequencer/tempo_test.go::TestEffectTickMapping`
- `mmpzify/internal/sequencer/events_test.go::TestTotalTicksRoundsToBar`
- `mmpzify/internal/sequencer/events_test.go::TestSetVolumeAndPanEvents`
- `mmpzify/internal/sequencer/events_test.go::TestSampleLatchResetsVolume`
- `mmpzify/internal/sequencer/events_test.go::TestEmptySamplePlanEvent`
- `mmpzify/internal/sequencer/events_test.go::TestNoteDurationUntilNextNote`
- `mmpzify/internal/sequencer/events_test.go::TestMonophonicCut`
- `mmpzify/internal/sequencer/events_test.go::TestNoteDetuneClamp`
- `mmpzify/internal/sequencer/events_test.go::TestNoteWithoutSampleWarning`
- `mmpzify/internal/sequencer/events_test.go::TestNoteWithoutPeriodWarning`
- `mmpzify/internal/sequencer/events_test.go::TestUsedPairsResolved`
- `mmpzify/internal/sequencer/events_test.go::TestRowLimit`

Integration tests:

- `mmpzify/internal/cli/plan_test.go::TestPlanEffectsOrderFixture`
- `mmpzify/internal/cli/plan_test.go::TestPlanJSONShape`
- `mmpzify/internal/cli/plan_test.go::TestPlanUsageErrors`
- `mmpzify/internal/cli/plan_test.go::TestPlanMissingFileExitCode`
- `mmpzify/internal/cli/plan_test.go::TestPlanAssumeChannels`
- `mmpzify/internal/cli/plan_test.go::TestPlanDXXWrap`
- `mmpzify/internal/cli/plan_test.go::TestPlanMaxRowsLimit`
- `mmpzify/internal/cli/plan_test.go::TestPlanStrict`

Fixtures:

- `testdata/mod/effects_order.mod` — exercises `Bxx`, `Dxx`, `E6x`, `EEx`.
- `testdata/mod/tempo.mod` — exercises `Fxx`.
- `testdata/mod/song_loop_bxx.mod` — last row jumps with `B00` into an already-played order.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_BPM_CLAMPED` | `TestBPMClamp` |
| `W_ORDER_OOB` | `TestOrderOutOfBounds` |
| `W_BAD_ORDER_ENTRY` | `TestOrderSkipMarker` |
| `W_MULTIPLE_JUMPS` | `TestMultipleJumpsWarning` |
| `W_BAD_BREAK_ROW` | `TestBadBreakRowWarning` |
| `W_SONG_LOOP` | `TestBxxSongLoopStopsOnce` |
| `E_ROW_LIMIT` | `TestRowLimit` |
| `W_F00` | `TestF00NoopWarning` |
| `W_NOTE_WITHOUT_SAMPLE` | `TestNoteWithoutSampleWarning` |
| `W_NOTE_WITHOUT_PERIOD` | `TestNoteWithoutPeriodWarning` |
| `W_DETUNE_CLAMPED` | `TestNoteDetuneClamp` |

Human checkpoint:

```bash
make build
./bin/mmpzify plan testdata/mod/tempo.mod
```

## Out of scope

- Pitch effect semantics (`009`).
- Volume slide, tremolo, pan, and note cut (`010`).
- Sample offset, retrigger, and note delay (`011`).
- LMMS XML (`006`).
- Non-MOD formats.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] 005.1 Implement the `tracker.Plan` and channel state model — plan/channel/event/tempo types and invariants; basic event tests compile and pass.
- [ ] 005.2 Implement order simulation with `Bxx` and `Dxx` — repeats, BCD rows, same-row interaction, out-of-bounds, `DXXWrap`, and `W_SONG_LOOP` termination; order tests pass.
- [ ] 005.3 Implement `E60`/`E6x` loops — per-channel loop start/counter, jump precedence, loop reset per order; loop tests pass.
- [ ] 005.4 Implement `EEx` row delay — extended row ticks, first-cell selection, no retrigger; row tests pass.
- [ ] 005.5 Implement `Fxx` tempo map and tick math — speed/BPM changes, clamping, 12-tick rows, sorted tempo points, MOD-to-LMMS tick mapping; tempo tests pass.
- [ ] 005.6 Implement base note/volume/pan events and durations — monophonic cuts, minimum duration, used pairs, total-tick rounding, row limit; event tests pass.
- [ ] 005.7 Implement the `plan` command and JSON summary — exact output shape, flags, and exit codes; CLI plan tests pass.
