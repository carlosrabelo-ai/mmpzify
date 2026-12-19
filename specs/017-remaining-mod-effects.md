# 017 — Remaining MOD effect semantics

- Status: `implementing`
- Depends on: `009`, `010`, `011`

## Goal

A user can hear glissando-stepped portamento, every ProTracker vibrato/tremolo waveform, deterministic dual-nibble volume slides, and deterministic multi-jump rows in a converted `.mmp` without the old unsupported-effect warnings.

## Invariants

From [000-constitution.md](000-constitution.md):

- Pitch is expressed as period and mapped with `KeyOffset + 12 * log2(ReferencePeriod / period)`.
- All periods are clamped to `113..856`.
- Continuous pitch effects use `prog="1"`; discrete semitone steps use `prog="0"`.
- Volume automation uses `amp` points on the `0..64` channel volume scale, clamped to `0..64`.
- Effect memory is per channel; warnings promote to errors under `--strict`.
- No XML schema or LMMS object ID changes are introduced.

Local invariants:

- `E3x` glissando affects only `3xx`/`5xy` tone portamento, not arpeggio, `1xx`/`2xx`, finetune, vibrato, or fine slides.
- Glissando state is per channel and persists until another `E3x`; default is off.
- Vibrato and tremolo waveform selectors persist per channel until another `E4x`/`E7x`; default waveform is `0` (sine).
- `Axy` with both nibbles nonzero follows one deterministic clamped per-tick formula instead of being dropped.
- Multiple `Bxx`/`Dxx` on the same row resolve by ascending channel precedence; `W_MULTIPLE_JUMPS` is no longer emitted.
- `W_EFFECT_UNSUPPORTED` for `E3x`, `W_WAVEFORM_UNSUPPORTED`, and `W_EFFECT_AMBIGUOUS` are retired for the implemented cases; other uses of stable codes are unchanged.

## Behavior

### Waveform selection and tables

Define the 64-entry waveform value for position `pos = 0..63` (masked with `&0x3F`):

```go
func waveValue(waveform, pos, channel int) int {
    p := pos & 0x3F
    switch waveform {
    case 0: // sine
        return int(vibTable[p])
    case 1: // ramp down/up, half-scale of the classic ramp
        if p < 32 {
            return -4 * p
        }
        return 4 * (p - 32)
    case 2: // square
        if p < 32 {
            return 127
        }
        return -127
    case 3: // deterministic random
        return int(int8(byte((p*73 + channel*29 + 17) & 0xFF)))
    default:
        return 0
    }
}
```

`vibTable` is the 64-entry sine table from `009`.

- Vibrato delta uses `waveValue(waveform, pos, channel) * depth / 16` (Go integer division toward zero).
- Tremolo delta uses `waveValue(waveform, pos, channel) * depth / 64`.
- Waveform selector nibble `x`:
  - `0..3` selects sine, ramp, square, random respectively and updates the channel's persistent selector.
  - `4..15` selects sine for that effect without a warning (existing fallback behavior preserved), and stores waveform `0`.
- `E4x` sets the vibrato waveform; `E7x` sets the tremolo waveform. The selector has no effect until a `4xy`/`6xy` or `7xy` effect runs.
- No `W_WAVEFORM_UNSUPPORTED` diagnostic is emitted for `E4x`/`E7x` values `1..3`.

### `E4x` / `E7x` waveform behavior

- `4xy`/`6xy` vibrato uses `waveValue(state.vibratoWaveform, state.vibratoPos, channel)` instead of the sine table. Position advance, memory, tick-zero no-advance, clamping, and persistent `vibratoPos` are unchanged from `009`.
- `7xy` tremolo uses `waveValue(state.tremoloWaveform, state.tremoloPos, channel)`. Position advance, memory, tick-zero no-advance, clamping, and persistent `tremoloPos` are unchanged from `010`.
- Random waveform uses the fixed formula in `waveValue`; it depends only on `pos` and the compact channel index, so output is deterministic.

### `E3x` — Glissando

New per-channel state:

```go
glissando   bool
slidePeriod int // continuous slide period while glissando is enabled
```

- `E3x` is handled at tick 0: `glissando = (param & 0x0F) != 0`. `E30` turns it off; any nonzero low nibble turns it on.
- While `glissando` is false, `3xx`/`5xy` tone portamento behaves exactly as in `009`.
- While `glissando` is true, `3xx`/`5xy` still advances a continuous slide value with the existing `toneSlide` rule:
  - On the first glissando slide tick for a note, initialize `state.slidePeriod = state.period`.
  - For each tick `t = 1..speed-1`, update `slidePeriod = toneSlide(slidePeriod, target, effectiveParam)`.
  - The audible period for that tick is the semitone snap:

```text
rawPitch     = pitchFromPeriod(slidePeriod)
snappedKey   = round(rawPitch)
snappedPeriod = round(428 * 2^((57 - snappedKey) / 12))
period(t)    = clamp(snappedPeriod, 113, 856)
```

- Tick 0 of the row keeps the current `state.period` (no snap until the first slide tick).
- Emit detune points for all row ticks with `prog="0"` when glissando is active; with glissando off keep `prog="1"`.
- Update `state.period` to `period(speed-1)` (the snapped final audible period).
- `glissando` does not affect `E3x` cells that have no active note; a later `3xx` on the channel still uses the stored flag.
- `E3x` no longer emits `W_EFFECT_UNSUPPORTED`.

### `Axy` — Both nibbles nonzero

- `x = param >> 4`, `y = param & 0x0F`.
- `x == 0 && y == 0`: no-op.
- For each tick `t = 1..speed-1`:
  - `state.volume = clamp(state.volume + x - y, 0, 64)`.
- Tick 0 keeps the current volume; emit an amp point at `rowTick` with the current volume and one amp point per tick with the resulting volume using `prog="1"`.
- No `W_EFFECT_AMBIGUOUS` diagnostic is emitted. `5xy`/`6xy` volume-slide portions use the same formula.
- If `x == y`, the net delta is zero and the volume remains constant for the row (points may still be emitted with the same value).

### Multiple `Bxx`/`Dxx` on one row

- Iterate channels in ascending channel index order.
- The first channel with `Bxx` supplies the jump target order; subsequent `Bxx` values on that row are ignored.
- The first channel with `Dxx` supplies the pattern-break parameter; subsequent `Dxx` values on that row are ignored.
- `Dxx` row decoding remains decimal-as-hex (`(param>>4)*10 + (param&0x0F)`) and rows above `63` clamp to `63` with `W_BAD_BREAK_ROW`.
- A row with both `Bxx` and `Dxx` (on the same or different channels) combines the first `B` order target and first `D` row target as before.
- `Bxx`-only jumps to row `0` of the target order; `Dxx`-only jumps to the next order at the target row, using `--dxx-wrap` rules unchanged.
- `W_MULTIPLE_JUMPS` is no longer emitted. Other jump warnings (`W_ORDER_OOB`, `W_BAD_BREAK_ROW`, `W_SONG_LOOP`) remain.

### Interaction with existing effects

- `E3x` and `E4x`/`E7x` share no state; `E3x` glissando must not alter waveform selectors.
- Waveform selectors persist across notes and rows; a new note does not reset the selected waveform or its existing position fields.
- `F00`, sample offsets, retrigger, delay, pattern loops, panning, and tempo behavior are unchanged.

### Diagnostics

| Code | Change |
| --- | --- |
| `W_EFFECT_UNSUPPORTED` | no longer emitted for `E3x` (still emitted for `E0x`/`EFx` until `018`, and S3M commands until `020`) |
| `W_WAVEFORM_UNSUPPORTED` | no longer emitted for `E4x`/`E7x`; code remains reserved |
| `W_EFFECT_AMBIGUOUS` | no longer emitted for `Axy` both nibbles; code remains reserved |
| `W_MULTIPLE_JUMPS` | no longer emitted; code remains reserved |

## Acceptance

Unit tests:

- `mmpzify/internal/sequencer/glissando_test.go::TestE3xToggleAndPersistence`
- `mmpzify/internal/sequencer/glissando_test.go::TestGlissandoSemitoneSteps`
- `mmpzify/internal/sequencer/glissando_test.go::TestGlissandoIgnoresNonPortamento`
- `mmpzify/internal/sequencer/vibrato_test.go::TestE4xWaveformSelection`
- `mmpzify/internal/sequencer/vibrato_test.go::TestRampSquareRandomDeltas`
- `mmpzify/internal/sequencer/vibrato_test.go::TestWaveformResetToSine`
- `mmpzify/internal/sequencer/tremolo_test.go::TestE7xWaveformSelection`
- `mmpzify/internal/sequencer/tremolo_test.go::TestTremoloWaveformDeltas`
- `mmpzify/internal/sequencer/volume_test.go::TestABothNibblesNetDelta`
- `mmpzify/internal/sequencer/volume_test.go::TestABothNibblesClamp`
- `mmpzify/internal/sequencer/order_test.go::TestMultipleJumpsFirstChannelWins`
- `mmpzify/internal/sequencer/order_test.go::TestCombinedBAndD`
- `mmpzify/internal/sequencer/order_test.go::TestNoMultipleJumpsWarning`
- `mmpzify/internal/sequencer/unsupported_test.go::TestE3xNoLongerWarns`
- `mmpzify/internal/sequencer/unsupported_test.go::TestWaveformNoLongerWarns`

Integration tests:

- `mmpzify/internal/cli/effects_remaining_test.go::TestGlissandoProject`
- `mmpzify/internal/cli/effects_remaining_test.go::TestWaveformProject`
- `mmpzify/internal/cli/effects_remaining_test.go::TestDualVolumeSlideProject`
- `mmpzify/internal/cli/effects_remaining_test.go::TestMultipleJumpProject`

Fixture:

- `testdata/mod/effects_remaining.mod` — exercises `E30`/`E31` with `3xx`, `E41`/`E42`/`E43`, `E72`/`E73`, dual-nibble `Axy`, and two channels with jump effects on one row.

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/effects_remaining.mod --output build/remaining.mmp
# open build/remaining.mmp in LMMS; confirm stepped glissando, non-sine vibrato/tremolo,
# dual-nibble volume movement, and the first-channel jump target
```

## Out of scope

- `E0x` filter, `EFx` invert loop, and loop-preserving `9xx` sample offsets (`018`).
- S3M sample/channel extensions (`019`) and S3M effect extensions (`020`).
- E4x/E7x "do not reset waveform position on new note" bit-2 hold behavior.
- Changing schema 1.2 XML or automation IDs.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 017.1 Implement `E3x` glissando — persistent per-channel flag, continuous slide period, semitone-snapped audible periods with `prog="0"`, and retirement of the `E3x` warning; glissando tests pass.
- [x] 017.2 Implement `E4x`/`E7x` waveform selection — deterministic sine/ramp/square/random values, persistent selectors, removal of `W_WAVEFORM_UNSUPPORTED`; vibrato/tremolo tests pass.
- [x] 017.3 Implement deterministic dual-nibble `Axy` volume slides — net clamped formula and retirement of `W_EFFECT_AMBIGUOUS`; volume tests pass.
- [x] 017.4 Implement deterministic multiple jump precedence — first ascending-channel `B`/`D` wins, combined jump unchanged, retirement of `W_MULTIPLE_JUMPS`; order tests pass.
- [ ] 017.5 Add the `effects_remaining.mod` fixture and end-to-end convert coverage — CLI integration tests pass and the LMMS checkpoint plays all four behaviors.
- [ ] 017.6 Update `README.md` and `README-PT.md` for the completed MOD effects and removed warnings — English/Portuguese sections match.
