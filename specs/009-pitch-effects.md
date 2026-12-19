# 009 — Pitch effects

- Status: `specified`
- Depends on: `008`

## Goal

A user can hear arpeggio, portamento, vibrato, and fine slides in a converted `.mmp`, synchronized to the MOD row/tick grid.

## Invariants

From [000-constitution.md](000-constitution.md):

- Pitch is expressed as `period` and converted with `pitch_semitones = 12 * log2(ReferencePeriod / period)`.
- Note key is `clamp(round(KeyOffset + pitch_semitones), 0, 127)`; per-note detuning is `clamp(key_raw - key, -60, 60)`.
- Normal rows are 12 LMMS ticks; MOD ticks per row come from `speed`.
- The sequencer emits events and detune points; the exporter writes XML.
- Common types come from `internal/tracker`.

Local invariants:

- A pitch effect never retriggers a sample unless the MOD cell explicitly supplies a new note/sample.
- Effect memory is per channel and per effect class.
- Arpeggio uses discrete detuning (`prog="0"`); slides and vibrato use linear interpolation (`prog="1"`).
- A note with no pitch effect and `abs(detune0) < 0.01` has no inline automation.
- All periods are clamped to `113..856`.
- Detuning values are clamped to `±60` semitones (`W_DETUNE_CLAMPED`).

## Behavior

### Pitch state

`sequencer.channelState` extends the state from `005` with:

```go
type pitchState struct {
    targetPeriod int
    vibratoPos   int
    vibratoSpeed int
    vibratoDepth int
    detuneOffset float64
}
```

`effectMemory` keys used in this spec: `"3xx"` (shared by `3xx` and `5xx`), `"4xy"` (shared by `4xy` and `6xy`).

### Applying pitch points to a note

Effects run after the base note/volume/pan handling for the cell (`005`). Numeric pitch effects require `state.noteActive && state.period > 0`; otherwise they are a no-op. Unsupported-effect warnings are still emitted when the effect cell is present.

For each MOD tick `t` in the row (`0 <= t < speed`), an effect produces a `period(t)`. This maps to a detune point on the active `NoteOn` event:

```text
absolute_tick = rowTick + floor(t * rowTicks / speed)
relative_tick = absolute_tick - event.Tick
value         = pitchFromPeriod(period(t)) - event.Key
prog          = 0 for arpeggio, 1 for continuous effects
```

- If the event has no point at tick 0, insert `{Tick: 0, Value: event.Detune, Prog: 1}` before the effect points.
- If a new point has the same tick as the previous point, it replaces the previous point.
- Skip points whose `relative_tick < 0`.
- The final `state.period` becomes `period(speed-1)`.

### `0xy` — Arpeggio

- `x = param >> 4`, `y = param & 0x0F`.
- `x == 0 && y == 0`: no-op.
- For `t = 0..speed-1`:
  - `phase = t % 3`
  - `offset = [0, x, y][phase]`
  - emit `{Tick: t, Value: event.Detune + offset, Prog: 0}`.
- Convert each point to a LMMS detune point using the mapping above.
- Do not retrigger; the note duration is unchanged.

### `1xx` / `2xx` — Period slides

- `xx == 0`: no-op (`1xx`/`2xx` have no memory).
- Tick 0 is unchanged.
- For `t = 1..speed-1`:
  - `1xx`: `period = max(113, period - xx)` (pitch up).
  - `2xx`: `period = min(856, period + xx)` (pitch down).
- Emit points for ticks `0..speed-1` with `prog="1"`.
- Update `state.period`.

### `3xx` — Tone portamento

- Effective parameter:
  - `param != 0`: store `state.effectMemory["3xx"] = param`, use `param`.
  - `param == 0`: reuse `state.effectMemory["3xx"]` (0 if unset).
- Target period:
  - If the cell has a nonzero period, set `state.targetPeriod = cell.Note`.
  - If `state.targetPeriod == 0` or the effective parameter is 0, no-op.
- If the cell has no instrument and the channel has an active note, do not create a new note (extend the current note and slide it).
- If the cell has an instrument/sample, create the note at the channel's current pitch and slide toward the target.
- For `t = 1..speed-1`: slide `period` toward `state.targetPeriod` by the effective parameter, stopping at the target; clamp to `113..856`.
- Emit points for ticks `0..speed-1` with `prog="1"`; update `state.period`.

### `4xy` — Vibrato

- `x = speed nibble`, `y = depth nibble`.
- Effective parameter uses `"4xy"` memory: if `xy != 0`, store and use it; if `xy == 0`, reuse stored value. If effective is 0, no-op.
- Tick 0: do not advance `vibratoPos`; point is the current `state.period`.
- For `t = 1..speed-1`:
  - `state.vibratoPos = (state.vibratoPos + x) & 0x3F`
  - `delta = (vibTable[state.vibratoPos] * y) / 16` using Go integer division toward zero.
  - `period = clamp(state.period + delta, 113, 856)`.
- Emit points for ticks `0..speed-1` with `prog="1"`.
- `state.period` is not overwritten by vibrato (vibrato oscillates around the base period).
- `state.vibratoPos` persists across rows on the channel.

`vibTable` is a 64-element table:

```go
var vibTable = [64]int8{
    0, 12, 25, 37, 49, 60, 71, 81, 90, 98, 106, 112, 117, 122, 125, 126,
    127, 126, 125, 122, 117, 112, 106, 98, 90, 81, 71, 60, 49, 37, 25, 12,
    0, -12, -25, -37, -49, -60, -71, -81, -90, -98, -106, -112, -117, -122, -125, -126,
    -127, -126, -125, -122, -117, -112, -106, -98, -90, -81, -71, -60, -49, -37, -25, -12,
}
```

### `5xy` / `6xy` — Combined pitch part

- `5xy` applies the `3xx` pitch behavior using `5xy`'s parameter and the shared `"3xx"` memory.
- `6xy` applies the `4xy` vibrato behavior using `6xy`'s parameter and the shared `"4xy"` memory.
- The volume-slide portion of `5xy`/`6xy` is implemented in `010`.

### `E1x` / `E2x` — Fine period slides

- Apply only at tick 0 (no memory):
  - `E1x`: `period = max(113, period - x)`
  - `E2x`: `period = min(856, period + x)`
- Update `state.period` and emit one point at tick 0 with `prog="1"`.

### `E5x` — Set finetune

- `ft = x > 7 ? x - 16 : x` (signed nibble).
- For the current and subsequent notes on the channel:
  `state.detuneOffset = (ft - Project.Samples[state.sample].Finetune) / 8`.
- Applied before note key rounding (see `008`).
- `x == 0` is a valid finetune, not a memory cue.
- The sample index used is the resolved sample for the cell (new instrument or latched sample).

### Unsupported pitch effects

- `E0x` (filter): no-op with `W_EFFECT_UNSUPPORTED`.
- `E3x` (glissando): no-op with `W_EFFECT_UNSUPPORTED`; slides stay smooth.
- `E4x` (vibrato waveform): waveform `0` is sine; low nibble values `1..3` emit `W_WAVEFORM_UNSUPPORTED` and fall back to sine. Other values use sine without a warning.
- `EFx` (invert loop): no-op with `W_EFFECT_UNSUPPORTED`; sample data is never modified.

These warnings become errors under `--strict`.

### XML examples — schema 1.2

Linear slide/vibrato (`prog="1"`):

```xml
<note key="57" vol="100" pan="0" len="72" pos="0">
  <automationpattern>
    <detuning pos="0" len="72" name="Note detuning" prog="1" tens="0" mute="0">
      <time pos="0" value="0"/>
      <time pos="12" value="0.8"/>
      <time pos="24" value="1.6"/>
    </detuning>
  </automationpattern>
</note>
```

Discrete arpeggio (`prog="0"`):

```xml
<note key="57" vol="100" pan="0" len="72" pos="0">
  <automationpattern>
    <detuning pos="0" len="72" name="Note detuning" prog="0" tens="0" mute="0">
      <time pos="0" value="0"/>
      <time pos="2" value="4"/>
      <time pos="4" value="7"/>
    </detuning>
  </automationpattern>
</note>
```

- The exported XML shape and attribute order are those defined in `008`; this spec only changes the point set and `prog`.
- Point values are clamped to `[-60, 60]`; any clamp emits `W_DETUNE_CLAMPED`.

## Acceptance

Unit tests:

- `mmpzify/internal/sequencer/memory_test.go::Test3xxMemory`
- `mmpzify/internal/sequencer/memory_test.go::Test4xyMemory`
- `mmpzify/internal/sequencer/memory_test.go::Test1xxHasNoMemory`
- `mmpzify/internal/sequencer/pitch_test.go::TestEffectDetunePointApplication`
- `mmpzify/internal/sequencer/arpeggio_test.go::TestPhaseCycle`
- `mmpzify/internal/sequencer/arpeggio_test.go::TestZeroZeroNoop`
- `mmpzify/internal/sequencer/arpeggio_test.go::TestArpeggioNoRetrigger`
- `mmpzify/internal/sequencer/portamento_test.go::Test1xxUpClamp`
- `mmpzify/internal/sequencer/portamento_test.go::Test2xxDownClamp`
- `mmpzify/internal/sequencer/portamento_test.go::Test3xxTargetReached`
- `mmpzify/internal/sequencer/portamento_test.go::Test3xxExtendsNoteWithoutInstrument`
- `mmpzify/internal/sequencer/portamento_test.go::TestE1xE2xTickZero`
- `mmpzify/internal/sequencer/vibrato_test.go::TestTableValues`
- `mmpzify/internal/sequencer/vibrato_test.go::TestTickZeroNoAdvance`
- `mmpzify/internal/sequencer/vibrato_test.go::TestDepthScaling`
- `mmpzify/internal/sequencer/vibrato_test.go::TestVibratoPosPersists`
- `mmpzify/internal/sequencer/finetune_test.go::TestE5xDetuneOffset`
- `mmpzify/internal/sequencer/finetune_test.go::TestE5xZeroValid`
- `mmpzify/internal/sequencer/combined_test.go::Test5xyRouting`
- `mmpzify/internal/sequencer/combined_test.go::Test6xyRouting`
- `mmpzify/internal/sequencer/unsupported_test.go::TestE0xWarning`
- `mmpzify/internal/sequencer/unsupported_test.go::TestE3xWarning`
- `mmpzify/internal/sequencer/unsupported_test.go::TestE4xWaveformWarning`
- `mmpzify/internal/sequencer/unsupported_test.go::TestE4xOtherWaveformNoWarning`
- `mmpzify/internal/sequencer/unsupported_test.go::TestEFxWarning`
- `mmpzify/internal/lmms/detune_test.go::TestLinearPointsSchema12`
- `mmpzify/internal/lmms/detune_test.go::TestDiscretePointsSchema12`
- `mmpzify/internal/lmms/detune_test.go::TestDetunePointClampWarning`

Integration tests:

- `mmpzify/internal/cli/pitch_test.go::TestArpeggioProject`
- `mmpzify/internal/cli/pitch_test.go::TestPortamentoProject`
- `mmpzify/internal/cli/pitch_test.go::TestVibratoProject`

Fixtures:

- `testdata/mod/effects_pitch.mod` — exercises `0xy`, `1xx`/`2xx`, `3xx`, `4xy`, `E1x`/`E2x`, `E5x`.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_DETUNE_CLAMPED` | `TestDetunePointClampWarning` |
| `W_EFFECT_UNSUPPORTED` | `TestE0xWarning`, `TestE3xWarning`, `TestEFxWarning` |
| `W_WAVEFORM_UNSUPPORTED` | `TestE4xWaveformWarning` |

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/effects_pitch.mod --output build/pitch.mmp
# open build/pitch.mmp in LMMS and play
```

## Out of scope

- Volume slides, tremolo, panning, and note cut (`010`).
- Sample offsets, retrigger, and delay (`011`).
- Schema 1.3 and `.mmpz` (out of v1 scope).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] 009.1 Implement pitch state, effect memory, and point application — shared memory, note-tick conversion, first-point/merge rules; memory and basic tests pass.
- [ ] 009.2 Implement arpeggio `0xy` — phase cycle, discrete points, zero-zero no-op, no retrigger; arpeggio tests pass.
- [ ] 009.3 Implement period slides `1xx`, `2xx`, `3xx`, `E1x`, `E2x` — clamping, target handling, tick-zero fine slides; portamento tests pass.
- [ ] 009.4 Implement vibrato `4xy` — table, depth scaling, tick-zero no-advance, memory; vibrato tests pass.
- [ ] 009.5 Implement combined `5xy`/`6xy` pitch routing — shared `3xx`/`4xy` memory; combined tests pass.
- [ ] 009.6 Implement `E5x` finetune and inline detune XML — signed nibble offset, `prog` selection, clamping; finetune and detune tests pass.
- [ ] 009.7 Implement unsupported-effect warnings and convert integration — `W_EFFECT_UNSUPPORTED`, `W_WAVEFORM_UNSUPPORTED`, CLI pitch tests pass.
