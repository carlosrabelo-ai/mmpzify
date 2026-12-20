# 020 — Extended S3M effects

- Status: `implementing`
- Depends on: `015`, `017`, `018`, `019`

## Goal

A user can plan and convert S3M modules using tremor, combined vibrato/portamento volume slides, S3M retrigger, S3M tremolo, fine vibrato, and the supported `S` special sub-effects, instead of receiving unsupported-effect warnings for them.

## Invariants

From [000-constitution.md](000-constitution.md):

- Existing MOD and S3M mappings from `015` remain unchanged except for the newly supported commands.
- S3M note/instrument/volume cells remain in `tracker.Cell`; `Event`/automation shapes and schema 1.2 XML remain unchanged.
- Volume automation uses `0..64` channel units scaled to amp `0..100`; pan uses `-100..100`; pitch uses detunes relative to note key.
- `--strict` promotes warnings; stable diagnostics and exit codes are preserved.
- Effect application is deterministic and uses the row/tick grid (`0..speed-1`).

Local invariants:

- New internal `Cell.Effect` values for S3M-specific effects are exported as integer constants from `internal/tracker`:
  ```go
  const (
      EffectS3MTremor      = 0x11
      EffectS3MRetrigger   = 0x12
      EffectS3MTremolo     = 0x13
      EffectS3MFineVibrato = 0x14
  )
  ```
- `Kxy` maps to existing MOD-style `6xy` (vibrato + volume slide); `Lxy` maps to existing `5xy` (tone portamento + volume slide).
- `Rxy` and `Uxy` reuse the waveform/position state fields of `4xy`/`6xy` (`vibratoPos`, `vibratoWaveform`, `tremoloPos`, `tremoloWaveform`) and do not share memory between MOD and S3M projects beyond the same channel state.
- Unsupported S3M commands/subcommands still emit `W_EFFECT_UNSUPPORTED` and drop only the command.
- S3M shared parameter memory (`%` memory from the format) is not added by this spec; a parameter of `00` is handled by each effect's documented zero rule.

## Behavior

### Extended parser mapping

`internal/s3m` maps the following commands in addition to the `015` table:

| S3M command | Meaning | `Cell.Effect` | `Cell.Param` |
| --- | --- | ---: | --- |
| `0x09` (I) | Tremor | `tracker.EffectS3MTremor` (0x11) | `info` |
| `0x0B` (K) | Vibrato + volume slide | `0x6` | `info` |
| `0x0C` (L) | Tone portamento + volume slide | `0x5` | `info` |
| `0x11` (Q) | Retrigger with volume change | `tracker.EffectS3MRetrigger` (0x12) | `info` |
| `0x12` (R) | Tremolo (S3M scaling) | `tracker.EffectS3MTremolo` (0x13) | `info` |
| `0x15` (U) | Fine vibrato | `tracker.EffectS3MFineVibrato` (0x14) | `info` |

`S` command (`0x13`) subcommands:

| S3M sub-command | Mapping |
| --- | --- |
| `S1x` | `Effect=0xE`, `Param=0x30 | (x != 0 ? 1 : 0)` (glissando off/on) |
| `S3x` | `Effect=0xE`, `Param=0x40 | (x & 0x03)` (vibrato waveform) |
| `S4x` | `Effect=0xE`, `Param=0x70 | (x & 0x03)` (tremolo waveform) |
| `S8x` | `Effect=0xE`, `Param=0x80 | (x & 0x0F)` (panning) |
| `SCx`, `x != 0` | `Effect=0xE`, `Param=0xC0 | (x & 0x0F)` (note cut after x ticks) |
| `SDx`, `x != 0` | `Effect=0xE`, `Param=0xD0 | (x & 0x0F)` (note delay x ticks) |
| `SC0`, `SD0` | dropped silently (no-op) |
| Any other `Sxy` | emit `W_EFFECT_UNSUPPORTED` with message `S3M effect S%02X is not supported` and drop the command |

- All other S3M commands (`M`, `N`, `P`, `V`, `W`, `Y`, `Z`) still emit `W_EFFECT_UNSUPPORTED` with the existing message format `S3M effect %02X is not supported` and are dropped.
- A command dropped for being unsupported does not discard the cell's note, instrument, or independent volume.

### `Ixy` — Tremor

- `x = param >> 4`, `y = param & 0x0F`.
- Applies only when a note is active on the channel; otherwise it updates no events for that row.
- The tremor pattern is a tick cycle of length `x + y + 2`: the first `y + 1` ticks are **off** (volume `0`), then `x + 1` ticks are **on** (channel's current `state.volume`).
- Per-channel state: `tremorCount int`, `lastTremorParam int`, `lastTremorRow bool`.
  - On the first `Ixy` row after a row without `I`, or when the parameter changes, set `tremorCount = 0`.
  - Consecutive `Ixy` rows with the same parameter continue `tremorCount` across the row boundary.
  - Any row whose cell has a non-`I` nonzero command sets `lastTremorRow=false`, so the next `Ixy` restarts at phase 0.
- For each row tick `t = 0..speed-1` where a note is active:
  - `phase = tremorCount % (x + y + 2)`;
  - `volume = 0` when `phase < y + 1`, else `state.volume`;
  - emit an amp automation point at `rowTick + floor(t*rowTicks/speed)` with value `ampValue(volume)` rendered from `volume/64*100` (integer `volume` scaled per existing `ampValue`) and `prog="0"`;
  - increment `tremorCount`.
- `state.volume` is never modified by tremor.
- At row tick 0 an amp point is emitted with the phase-0 value (off).

### `Qxy` — Retrigger with volume change

- `x = param >> 4`, `y = param & 0x0F`.
- `y == 0`: no-op.
- If no note is active on the channel at that row, no-op.
- Base event is the latest `NoteOn` on the channel (the note created in this row if present, otherwise the sustaining note).
- For each tick `t = y, 2y, 3y, ...` while `t < speed`:
  1. apply the volume-change table to the channel's current `state.volume`, clamp to `0..64`:

     | `x` | change |
     | ---: | --- |
     | `0` | none |
     | `1` | `-1` |
     | `2` | `-2` |
     | `3` | `-4` |
     | `4` | `-8` |
     | `5` | `-16` |
     | `6` | `floor(volume * 10 / 16)` |
     | `7` | `floor(volume / 2)` |
     | `8` | none |
     | `9` | `+1` |
     | `A` | `+2` |
     | `B` | `+4` |
     | `C` | `+8` |
     | `D` | `+16` |
     | `E` | `floor(volume * 24 / 16)` |
     | `F` | `min(64, volume * 2)` |

  2. append a copy of the base `NoteOn` at tick `rowTick + floor(t*rowTicks/speed)` with:
     - `Volume = float64(state.volume)`;
     - `Cut=false`, `CutTick=0`, `DetunePoints=nil`, `Duration=0`;
     - `Sample`, `Period`, `Key`, `Detune`, `Offset`, `Filtered`, `Mutation`, `Pan`, `SampleVolume` copied from the base event.
  3. update the channel's active note index to the new event.
- The previous note is cut at the retrigger tick by the normal duration pass.
- If `x == y == 0`, no-op. If `x` is `0`, volume is unchanged before each retrigger.
- `Q` with `y >= speed` performs no retrigger and emits no warning.

### `Rxy` — S3M tremolo

- `x = param >> 4`, `y = param & 0x0F`.
- Effective speed step is `4*x` and effective depth is `4*y`.
- Requires an active note; if `x == 0 && y == 0`, no-op.
- Tick 0: emit amp point at `rowTick` with the current `state.volume` and `prog="1"`; do not advance `tremoloPos`.
- For `t = 1..speed-1`:
  - `tremoloPos = (tremoloPos + 4*x) & 0x3F`;
  - `delta = waveValue(tremoloWaveform, tremoloPos, channel) * (4*y) / 64` (Go integer division toward zero);
  - `volume = clamp(state.volume + delta, 0, 64)`;
  - emit an amp point at `rowTick + floor(t*rowTicks/speed)` with value derived from `volume` and `prog="1"`.
- `state.volume` is not modified; `tremoloPos` persists across rows.

### `Uxy` — Fine vibrato

- `x = param >> 4`, `y = param & 0x0F`.
- Requires an active note; if `x == 0 && y == 0`, no-op.
- Tick 0: emit current `state.period`; do not advance `vibratoPos`.
- For `t = 1..speed-1`:
  - `vibratoPos = (vibratoPos + x) & 0x3F`;
  - `delta = waveValue(vibratoWaveform, vibratoPos, channel) * y / 64` (four times finer than `4xy`'s `/16`);
  - `period = clamp(state.period + delta, 113, 856)`;
  - emit detune point for the current active `NoteOn` (`prog="1"`).
- `state.period` is not overwritten; `vibratoPos` persists across rows.

### `Kxy` / `Lxy`

- `Kxy` uses the existing `6xy` handler: vibrato with shared `4xy` memory followed by the `Axy` volume slide rules (including the `017` dual-nibble formula).
- `Lxy` uses the existing `5xy` handler: tone portamento with shared `3xx` memory followed by the same volume slide.
- In S3M input, `K`/`L` values of `00` use the existing effect-handler memory rules; no new memory table is introduced.

### Diagnostics

| Code | Change |
| --- | --- |
| `W_EFFECT_UNSUPPORTED` | no longer emitted for `I`, `K`, `L`, `Q`, `R`, `U`, and the supported `S` sub-commands; still emitted for `M`, `N`, `P`, `V`, `W`, `Y`, `Z`, and other `S` sub-commands with message `S3M effect %02X is not supported` |

No new diagnostic codes are introduced. Existing `W_EFFECT_UNSUPPORTED` under `--strict` still fails parsing/sequencing with exit `4` for unsupported commands.

## Acceptance

Unit tests:

- `mmpzify/internal/s3m/effect_ext_test.go::TestExtendedCommandMapping`
- `mmpzify/internal/s3m/effect_ext_test.go::TestSpecialCommandMapping`
- `mmpzify/internal/s3m/effect_ext_test.go::TestUnsupportedExtendedWarnings`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MTremorPattern`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MTremorRestart`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MRetriggerTable`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MRetriggerTicks`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MTremoloScale`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MFineVibratoScale`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MZeroParameters`
- `mmpzify/internal/sequencer/s3m_effects_test.go::TestS3MSpecialEffectsRouting`

CLI tests:

- `mmpzify/internal/cli/s3m_effects_test.go::TestPlanS3MExtendedEffects`
- `mmpzify/internal/cli/s3m_effects_test.go::TestConvertS3MExtendedEffects`
- `mmpzify/internal/cli/s3m_effects_test.go::TestS3MUnsupportedCommandWarning`

Fixture:

- `testdata/s3m/effects_extended.s3m` — S3M with one active PCM channel, packed pattern rows exercising `Ixy`, `Kxy`, `Lxy`, `Qxy`, `Rxy`, `Uxy`, supported `S1x`/`S3x`/`S4x`/`S8x`/`SCx`/`SDx`, and one unsupported `Mxx` command for warning coverage.

Human checkpoint:

```bash
make build
./bin/mmpzify plan testdata/s3m/effects_extended.s3m
./bin/mmpzify convert testdata/s3m/effects_extended.s3m --output build/s3m_ext.mmp
# open build/s3m_ext.mmp in LMMS: tremor gates volume, Q retriggers change volume,
# R/U modulate volume/pitch, S sub-effects map to MOD E effects
```

## Out of scope

- S3M `M`/`N` (channel volume/slide), `P` (panning slide), `V`/`W` (global volume/slide), `Y` (panbrello), and `Z` (MIDI macro) remain unsupported warnings.
- `S2x` finetune, `SBx` pattern loop, `SEx` pattern delay, `SAx` stereo control, `S0x` filter, `S5x`/`S6x`/`S9x`/`SFx` remain unsupported warnings.
- S3M shared `%` parameter memory and `Hx0`/`H80` quirk handling.
- DP30ADPCM, OPL/Adlib synthesis, and offline audio rendering.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 020.1 Extend S3M parser mapping and tracker effect constants — map `I`, `K`, `L`, `Q`, `R`, `U` and supported `S` sub-commands, keep unsupported warnings; parser effect tests pass.
- [x] 020.2 Implement S3M `Ixy` tremor and `Qxy` retrigger — tick phase gating, restart rules, volume-change table, retrigger events; sequencer tests pass.
- [x] 020.3 Implement S3M `Rxy` tremolo and `Uxy` fine vibrato — scaling formulas, waveform/position state, automation points; sequencer tests pass.
- [ ] 020.4 Add the `effects_extended.s3m` fixture and CLI coverage — plan/convert of extended effects and unsupported-command warning; CLI tests pass.
- [ ] 020.5 Update `README.md` and `README-PT.md` for extended S3M effects and remaining unsupported commands — English/Portuguese sections match.
