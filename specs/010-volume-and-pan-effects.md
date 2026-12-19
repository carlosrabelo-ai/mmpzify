# 010 — Volume and pan effects

- Status: `specified`
- Depends on: `009`

## Goal

A user can hear volume slides, tremolo, panning, note cuts, and set-volume commands in a converted `.mmp`, with changes applied at the correct ticks.

## Invariants

From [000-constitution.md](000-constitution.md):

- Note volume range is `0..200`; this project uses `0..100`.
- Note pan range is `-100..100`.
- Sample volume is `0..64`; channel volume is `0..64`.
- AFP `amp` uses `0..100` in this project.
- Automation IDs are unique and deterministic.
- Automation points are positioned on the absolute song tick axis; clips start at `pos="0"`.
- Schema 1.2 uses `<automationpattern>` and track `type="5"`.

Local invariants:

- A track without continuous volume/pan effects uses static note attributes only.
- A track with any continuous volume effect uses `amp` automation and a sample-only note volume.
- A track with any continuous pan effect uses `pan` automation and `note.pan=0`.
- Automation clips and object IDs are emitted only when automation exists for that track.
- Automation curves are keyed by `(channel, sample, offset)` matching the track they belong to.

## Behavior

### Static volume

For a note on a track without `amp` automation:

```text
noteVol = round(100 * (sampleVolume/64) * (channelVolume/64))
```

- Clamp to `0..100`.
- `sampleVolume` is `tracker.Sample.Volume`; `channelVolume` is `Event.Volume` (default `64`).
- A sample with volume `0` produces `noteVol = 0`; its track may still exist.
- Formula uses `math.Round` (half away from zero).

### Automated volume

When a track has any of `Axy`, `7xy`, `EAx`, `EBx`, or a mid-note `Cxx`/`ECx` amplitude point:

```text
noteVol = round(100 * sampleVolume / 64) // clamp 0..100
amp(t)  = 100 * channelVolume(t) / 64    // clamp 0..100
```

Effective amplitude is the product. `amp(t)` is written in raw channel volume units `0..64` scaled to AFP `0..100` by `amp(t) = 100 * channelVolume / 64`.

AFP model (child of `<audiofileprocessor>`):

```xml
<audiofileprocessor src="/abs/path/song_S01.wav" reversed="0" looped="0" amp="100"
                    sframe="0" eframe="1" lframe="0" stutter="0" interp="1">
  <amp id="1001" value="100" scale_type="linear"/>
</audiofileprocessor>
```

- `amp` child attributes order: `id`, `value`, `scale_type`.
- `value` is the first `amp` point value, formatted with at most 6 decimals and trailing zeros trimmed.
- The track's notes use the sample-only `noteVol` from above (not the static product).

Pan model (child of `<instrumenttrack>`, before `<instrument>`):

```xml
<instrumenttrack vol="100" pan="0" pitch="0" pitchrange="1" basenote="57" usemasterpitch="1">
  <pan id="1002" value="0" scale_type="linear"/>
  <instrument name="audiofileprocessor">...</instrument>
</instrumenttrack>
```

- `pan` child attributes order: `id`, `value`, `scale_type`.
- When a track has pan automation, every note on that track writes `pan="0"`.

### `Cxx` — Set volume

- `volume = min(xx, 64)`; `xx > 64` emits `W_VOLUME_CLAMPED`.
- At tick 0 of the row, set `state.volume = volume`.
- `005` appends `EventSetVolume{Tick: rowTick, Volume: float64(volume)}` at the row tick.
- If no note is active, this changes the default volume for later notes.
- If a note is active on the channel, add an `amp` point at the row tick with `prog="0"` and value `ampValue(volume)`.

### `Axy` — Volume slide

- Requires an active note on the channel.
- `x = param >> 4`, `y = param & 0x0F`.
- `x == 0 && y == 0`: no-op.
- `x > 0 && y > 0`: no-op with `W_EFFECT_AMBIGUOUS`.
- `x > 0` (and `y == 0`): each tick `t = 1..speed-1`, `volume = clamp(volume + x, 0, 64)`.
- `y > 0` (and `x == 0`): each tick `t = 1..speed-1`, `volume = clamp(volume - y, 0, 64)`.
- Emit an `amp` point at the row tick (`prog="1"`, current volume) and one point per tick `t = 1..speed-1` (`prog="1"`) at `rowTick + floor(t * rowTicks / speed)`.
- Update `state.volume` to the final value.

### `EAx` / `EBx` — Fine volume slide

- Requires an active note on the channel.
- Apply only at tick 0:
  - `EAx`: `state.volume = clamp(state.volume + x, 0, 64)`
  - `EBx`: `state.volume = clamp(state.volume - x, 0, 64)`
- Emit one `amp` point at the row tick with `prog="1"` and `ampValue(state.volume)`.

### `7xy` — Tremolo

- Requires an active note on the channel.
- `x = speed nibble`, `y = depth nibble`.
- Effective parameter uses `"7xy"` memory: if `xy != 0`, store and use it; if `xy == 0`, reuse stored value. If effective is 0, no-op.
- Tick 0: do not advance `tremoloPos`; emit point at row tick with current `state.volume` (`prog="1"`).
- For `t = 1..speed-1`:
  - `state.tremoloPos = (state.tremoloPos + x) & 0x3F`
  - `delta = (vibTable[state.tremoloPos] * y) / 64` using Go integer division toward zero.
  - `volume = clamp(state.volume + delta, 0, 64)`.
  - Emit an `amp` point at `rowTick + floor(t * rowTicks / speed)` with `prog="1"`.
- `state.volume` is not modified by tremolo; `state.tremoloPos` persists across rows.

`vibTable` is the 64-entry table from `009`.

### `8xx` — Panning

```text
panLmms = clamp(round((xx - 128) * 100 / 127), -100, 100)
```

- `xx = 0` is hard left (`-100`); `xx = 255` is hard right (`100`).
- `E8x` uses `xx * 255 / 15` as the 0..255 pan value.
- Apply at the row before note creation: update `state.pan`.
- A note created on that row gets `note.pan = state.pan`.
- `8xx` appends `EventSetPan{Tick: rowTick, Pan: state.pan}` in `005`.
- If a note is active on the channel, no new note was created on this row, and the row has an `8xx`/`E8x` effect:
  - add a pan automation point at the row tick with `prog="0"` and value `state.pan`;
  - the track's notes with pan automation still use `state.pan` at note start for the point value, but write `note.pan=0` in XML.
- A track with any pan point writes the `<pan>` model and omits `note.pan` values (uses `0`).

### `ECx` — Note cut

- `x = param & 0x0F`; applies to the current (latest) active note on the channel.
- `x >= speed`: ignored (no warning).
- `x < speed`: set `event.Cut = true` and `event.CutTick = rowTick + floor(x * rowTicks / speed)`.
- The sequencer sets the note duration to `max(1, CutTick - event.Tick)`.
- If the note's track uses `amp` automation, append an `amp` point at `CutTick` with `value = 0` and `prog="0"`.
- When `CutTick <= event.Tick` (cut at note start), the exported note writes `vol="0"`.

### Unsupported volume/pan effects

- `E7x` (tremolo waveform): waveform `0` is sine; low nibble values `1..3` emit `W_WAVEFORM_UNSUPPORTED` and fall back to sine. Other values use sine without a warning.

These warnings become errors under `--strict`.

### Automation tracks and IDs

IDs:

- Per-track `amp` and `pan` IDs are allocated from `1000..1999`.
- Allocation order follows track order `(channel, sample, offset)` ascending; for each track, `amp` before `pan`.
- If an ID is required and no ID remains, `Export` fails with `E_AUTOMATION_ID_EXHAUSTED` (exit `5`).
- Tempo ID is `2001` (from `008`).
- IDs are unique and deterministic in a project.

Automation track XML (schema 1.2), emitted immediately after the instrument track it controls:

```xml
<track type="5" name="AUTO Channel 1 · amp" solo="0" muted="0">
  <automationtrack/>
  <automationpattern pos="0" len="192" name="amp" prog="0" tens="0" mute="0">
    <time pos="0" value="100"/>
    <time pos="2" value="96"/>
    <object id="1001"/>
  </automationpattern>
</track>
```

- Track attribute order: `type="5"`, `name`, `solo="0"`, `muted="0"`; name is `AUTO <track name> · amp` or `AUTO <track name> · pan`.
- `automationpattern` attribute order: `pos="0"`, `len`, `name` (`"amp"` or `"pan"`), `prog`, `tens="0"`, `mute="0"`.
- `prog` is the first point's `Prog` (`0` for set-volume/pan steps, `1` for slides/tremolo).
- `len = max(plan.TotalTicks, last point tick)`.
- Each point writes `<time pos="<tick>" value="<value>"/>`; values are formatted with at most 6 decimals and trailing zeros trimmed.
- One `<object id="<ID>"/>` follows the last `<time>`.
- The matching model ID (`<amp id>` or `<pan id>`) equals this object ID.
- The tempo automation track from `008` follows all per-track automation tracks.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `W_VOLUME_CLAMPED` | WARNING | `Cxx` parameter > 64 |
| `W_EFFECT_AMBIGUOUS` | WARNING | `Axy` with both nibbles nonzero |
| `W_WAVEFORM_UNSUPPORTED` | WARNING | `E7x` waveform `1..3` |
| `E_AUTOMATION_ID_EXHAUSTED` | ERROR | more than 1000 per-track automation IDs required |

## Acceptance

Unit tests:

- `mmpzify/internal/lmms/volume_test.go::TestStaticProduct`
- `mmpzify/internal/lmms/volume_test.go::TestSampleZeroVolume`
- `mmpzify/internal/lmms/volume_test.go::TestAutomatedNoteVolume`
- `mmpzify/internal/sequencer/volume_test.go::TestCxxClampWarning`
- `mmpzify/internal/sequencer/volume_test.go::TestCxxUpdatesDefaultVolume`
- `mmpzify/internal/sequencer/volume_test.go::TestCxxMidNoteAmpPoint`
- `mmpzify/internal/sequencer/volume_test.go::TestAUp`
- `mmpzify/internal/sequencer/volume_test.go::TestADown`
- `mmpzify/internal/sequencer/volume_test.go::TestABothNonzeroNoop`
- `mmpzify/internal/sequencer/volume_test.go::TestAAmbiguousWarning`
- `mmpzify/internal/sequencer/volume_test.go::TestEAxEBxTickZero`
- `mmpzify/internal/sequencer/tremolo_test.go::TestDepthScaling`
- `mmpzify/internal/sequencer/tremolo_test.go::TestClamp`
- `mmpzify/internal/sequencer/tremolo_test.go::TestMemory`
- `mmpzify/internal/sequencer/tremolo_test.go::TestTremoloPosPersists`
- `mmpzify/internal/sequencer/pan_test.go::TestModToLMMSMapping`
- `mmpzify/internal/sequencer/pan_test.go::TestE8xMapping`
- `mmpzify/internal/sequencer/pan_test.go::TestPanMidNoteAutomation`
- `mmpzify/internal/sequencer/cut_test.go::TestCutAtTick`
- `mmpzify/internal/sequencer/cut_test.go::TestCutAtZero`
- `mmpzify/internal/sequencer/cut_test.go::TestCutWritesZeroVolume`
- `mmpzify/internal/sequencer/cut_test.go::TestCutGESpeedIgnored`
- `mmpzify/internal/sequencer/unsupported_test.go::TestE7xWaveformWarning`
- `mmpzify/internal/lmms/automation_test.go::TestAmpChildAndObjectID`
- `mmpzify/internal/lmms/automation_test.go::TestPanChildAndObjectID`
- `mmpzify/internal/lmms/automation_test.go::TestIDRange`
- `mmpzify/internal/lmms/automation_test.go::TestIDsUnique`
- `mmpzify/internal/lmms/automation_test.go::TestAmpAllocatedBeforePan`
- `mmpzify/internal/lmms/automation_test.go::TestAutomationTrackPlacement`
- `mmpzify/internal/lmms/automation_test.go::TestIDExhaustion`

Integration tests:

- `mmpzify/internal/cli/volume_test.go::TestVolumeSlideProject`
- `mmpzify/internal/cli/volume_test.go::TestTremoloProject`
- `mmpzify/internal/cli/volume_test.go::TestPanningProject`
- `mmpzify/internal/cli/volume_test.go::TestNoteCutProject`

Fixtures:

- `testdata/mod/effects_volume.mod` — exercises `Cxx`, `Axy`, `7xy`, `8xx`, `ECx`.

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_VOLUME_CLAMPED` | `TestCxxClampWarning` |
| `W_EFFECT_AMBIGUOUS` | `TestAAmbiguousWarning` |
| `W_WAVEFORM_UNSUPPORTED` | `TestE7xWaveformWarning` |
| `E_AUTOMATION_ID_EXHAUSTED` | `TestIDExhaustion` |

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/effects_volume.mod --output build/volume.mmp
# open build/volume.mmp in LMMS and play
```

## Out of scope

- Sample offsets, retrigger, and note delay (`011`).
- Schema 1.3 and `.mmpz` (out of v1 scope).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] 010.1 Implement static note volume mapping — sample × channel volume, clamping, zero-volume samples; volume tests pass.
- [ ] 010.2 Implement `amp`/`pan` models and automation tracks — child XML, IDs `1000–1999`, object refs, track placement, exhaustion error; automation tests pass.
- [ ] 010.3 Implement volume slides — `Axy`, `EAx`/`EBx`, `Cxx` mid-note point, clamping, ambiguity warning; volume tests pass.
- [ ] 010.4 Implement tremolo `7xy` and `E7x` waveform warning — table scaling, clamping, memory, persistent position, waveform fallback warning; tremolo tests pass.
- [ ] 010.5 Implement panning — `8xx`/`E8x` mapping, note pan versus automation, pan model; pan tests pass.
- [ ] 010.6 Implement note cut `ECx` — tick truncation, amp point, `vol=0` at start, ignore `x >= speed`; cut tests pass.
- [ ] 010.7 Wire volume/pan/cut into `convert` — CLI volume/pan/cut integration tests pass and LMMS checkpoint verified.
