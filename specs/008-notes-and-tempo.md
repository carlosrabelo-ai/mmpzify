# 008 — Notes and tempo

- Status: `specified`
- Depends on: `007`

## Goal

A user can open a converted `.mmp` in LMMS and hear the MOD melody with correct note keys, lengths, inline detuning, and tempo changes.

## Invariants

From [000-constitution.md](000-constitution.md):

- `pitch_semitones = 12 * log2(ReferencePeriod / period)`.
- `key_raw = 57 + pitch_semitones`; `note_key = clamp(round(key_raw), 0, 127)`; `detune0 = key_raw - note_key`.
- `KeyOffset = 57`, `MaxDetuning = 60`.
- `bpm_lmms = 6 * bpm_mod / speed`.
- Normal rows are 12 LMMS ticks; bars are 192 ticks.
- Schema 1.2 notes omit a `type` attribute.
- Automation IDs are unique and deterministic; tempo ID is `2001`.

Local invariants:

- A note key is in `0..127`.
- A note duration is at least one tick.
- Every note belongs to the track for its `(channel, sample, offset)` pair.
- A note element is ordered by `(tick)` ascending on its track.
- Tempo automation references exactly one `<bpm id="2001">` model id.
- `--strict` suppresses writing when any export-planning warning exists.

## Behavior

### Period to key and detuning

```text
pitch_semitones = 12 * log2(ReferencePeriod / period)
key_raw         = KeyOffset + pitch_semitones + E5x_offset
note_key        = clamp(round(key_raw), 0, 127)
detune0         = key_raw - note_key
```

- `E5x_offset` is `0` until `009` defines set-finetune.
- `period == 0` reuses the channel's current period; `005` already handles skipping when none exists.
- `round` uses Go `math.Round` (half away from zero).
- `detune0` is clamped to `[-60, 60]`; clamping emits `W_DETUNE_CLAMPED`.
- Inline detuning automation is omitted when all emitted values are `0` within `0.01` semitones.

### Note durations

- Duration comes from `tracker.Plan` and is at least 1 tick.
- A new note on the same channel ends the previous note at the same tick.
- If the plan ends while a note is active, duration is `TotalTicks - Tick`.
- `ECx` note cut (`010`) truncates the duration to `CutTick - Tick`, minimum 1.

### Note XML — schema 1.2

```xml
<pattern type="1" name="Channel 1" pos="0" muted="0" steps="16">
  <note key="57" vol="100" pan="0" len="24" pos="0"/>
  <note key="59" vol="80" pan="0" len="12" pos="24">
    <automationpattern>
      <detuning pos="0" len="12" name="Note detuning" prog="1" tens="0" mute="0">
        <time pos="0" value="0.25"/>
      </detuning>
    </automationpattern>
  </note>
</pattern>
```

- Attribute order: `key`, `vol`, `pan`, `len`, `pos`.
- `pos` and `len` are ticks relative to the pattern (`pos` is absolute LMMS tick from song start; periodic clip is `pos="0"`).
- `vol` is `0..100` in this project (LMMS accepts `0..200`).
- `pan` is `-100..100`.
- Notes are sorted by `Tick` ascending; equal ticks keep event emission order.
- The pattern element is the same `<pattern type="1" name="<track name>" pos="0" muted="0" steps="16">` element from `006`/`007`.

Static note volume in this spec:

```text
vol = clamp(round(100 * (SampleVolume / 64) * (Event.Volume / 64)), 0, 100)
```

where `SampleVolume = Project.Samples[event.Sample].Volume` and `Event.Volume` is the channel volume (`0..64`). `010` supersedes this formula for tracks with continuous volume automation.

### Inline detune automation

When a note needs detuning:

- If `Event.DetunePoints` is non-empty, use those points. The first point is at tick 0 with value `Event.Detune` unless an effect supplies a tick-0 point (the effect point replaces it).
- Otherwise, if `abs(Event.Detune) >= 0.01`, emit one point `{Tick: 0, Value: Event.Detune, Prog: 1}`.
- Otherwise emit no `<automationpattern>`.
- Each point value is clamped to `[-60, 60]`; any clamp emits `W_DETUNE_CLAMPED`.
- `<detuning>` attribute order: `pos="0"`, `len="<duration>"`, `name="Note detuning"`, `prog`, `tens="0"`, `mute="0"`.
- `prog` is the first point's `Prog` (`0` discrete, `1` linear).
- `<time>` attribute order: `pos`, `value` (formatted with at most 6 decimals, trailing zeros trimmed).
- `<automationpattern>` contains exactly one `<detuning>` element.

### Tempo automation

If `len(plan.Tempo) <= 1`:

```xml
<head bpm="125" timesig_numerator="4" timesig_denominator="4"
      mastervol="100" masterpitch="0"/>
```

If `len(plan.Tempo) > 1`:

```xml
<head timesig_numerator="4" timesig_denominator="4" mastervol="100" masterpitch="0">
  <bpm id="2001" value="125" scale_type="linear"/>
</head>
```

and, after all instrument and per-track automation tracks, emit:

```xml
<track type="5" name="AUTO Tempo" solo="0" muted="0">
  <automationtrack/>
  <automationpattern pos="0" len="192" name="bpm" prog="0" tens="0" mute="0">
    <time pos="0" value="125"/>
    <time pos="48" value="150"/>
    <object id="2001"/>
  </automationpattern>
</track>
```

Rules:

- Template values in `<head bpm>`, `<bpm value>`, and `<time value>` are `TempoPoint.BPMLmms` (the LMMS BPM), formatted with at most 3 decimals and trailing zeros trimmed.
- In static mode (`<= 1` point) the `bpm` attribute is always present; when no tempo point exists use `125`.
- In automated mode the `<head>` keeps attribute order `timesig_numerator`, `timesig_denominator`, `mastervol`, `masterpitch` (no `bpm` attribute) and one `<bpm>` child with attribute order `id`, `value`, `scale_type`.
- Tempo automation track attributes order: `type="5"`, `name="AUTO Tempo"`, `solo="0"`, `muted="0"`.
- `automationpattern` attributes order: `pos="0"`, `len`, `name="bpm"`, `prog="0"`, `tens="0"`, `mute="0"`.
- `len` is `max(plan.TotalTicks, tick of last tempo point)`.
- Each tempo point emits one `<time pos="<tick>" value="<BPMLmms>"/>` in increasing tick order, followed by one `<object id="2001"/>`.
- Tempo track is the last track in the song.

### Track routing

- Notes are placed on the track whose `(channel, sample, offset)` matches the event, using the track names and order from `007`.
- Notes whose sample is empty are skipped with `W_NOTE_EMPTY_SAMPLE` (see `007`).
- If a non-empty sample note has no matching track, `Export` fails with `E_INTERNAL_TRACK_MISSING`.

### Clip length and trailing silence

- `TotalTicks` is already a multiple of 192 (or `0`).
- Schema 1.2 `<pattern>` has no explicit `len`; LMMS derives clip length from notes.
- For each track that contains at least one emitted note, if the last note ends before `plan.TotalTicks`, append one silent note to preserve the length:

```xml
<note key="0" vol="0" pan="0" len="1" pos="<TotalTicks - 1>"/>
```

- Tracks with no notes remain empty patterns.
- Tracks that already end at or after `plan.TotalTicks` get no silent note.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `W_NOTE_WITHOUT_PERIOD` | WARNING | note has no period and no previous period (`005`) |
| `W_DETUNE_CLAMPED` | WARNING | detune value outside `±60` |
| `E_INTERNAL_TRACK_MISSING` | ERROR | non-empty note has no track |

## Acceptance

Unit tests:

- `mmpzify/internal/sequencer/pitch_test.go::TestC2Key`
- `mmpzify/internal/sequencer/pitch_test.go::TestC1Key`
- `mmpzify/internal/sequencer/pitch_test.go::TestFractionalDetune`
- `mmpzify/internal/sequencer/pitch_test.go::TestZeroPeriodUsesPrevious`
- `mmpzify/internal/sequencer/pitch_test.go::TestNoteWithoutPeriodWarning`
- `mmpzify/internal/lmms/note_test.go::TestSchema12NoteAttributes`
- `mmpzify/internal/lmms/note_test.go::TestNoteOrdering`
- `mmpzify/internal/lmms/note_test.go::TestStaticNoteVolume`
- `mmpzify/internal/lmms/note_test.go::TestMinimumNoteDuration`
- `mmpzify/internal/lmms/detune_test.go::TestDetuneInlineSchema12`
- `mmpzify/internal/lmms/detune_test.go::TestDetuneOmittedWhenZero`
- `mmpzify/internal/lmms/detune_test.go::TestDetunePointClampWarning`
- `mmpzify/internal/lmms/track_test.go::TestNoteGoesToPairTrack`
- `mmpzify/internal/lmms/track_test.go::TestMonophonicCut`
- `mmpzify/internal/lmms/track_test.go::TestMissingTrackError`
- `mmpzify/internal/lmms/tempo_test.go::TestStaticBPMAttribute`
- `mmpzify/internal/lmms/tempo_test.go::TestChangingBPMAutomation`
- `mmpzify/internal/lmms/tempo_test.go::TestObjectIDResolves`
- `mmpzify/internal/lmms/tempo_test.go::TestTempoAutomationLength`
- `mmpzify/internal/lmms/clip_test.go::TestTotalTicksRoundsToBar`
- `mmpzify/internal/lmms/clip_test.go::TestSchema12TrailingSilenceNote`
- `mmpzify/internal/lmms/clip_test.go::TestNoTrailingSilenceWhenEmpty`

Integration tests:

- `mmpzify/internal/cli/melody_test.go::TestMelodySchema12`
- `mmpzify/internal/cli/melody_test.go::TestNoteCountAndPitch`
- `mmpzify/internal/cli/melody_test.go::TestTempoAutomationProject`

Diagnostic coverage:

| Code | Test |
| --- | --- |
| `W_NOTE_WITHOUT_PERIOD` | `TestNoteWithoutPeriodWarning` |
| `W_DETUNE_CLAMPED` | `TestDetunePointClampWarning` |
| `E_INTERNAL_TRACK_MISSING` | `TestMissingTrackError` |

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/one_sample.mod --output build/melody.mmp
# open build/melody.mmp in LMMS and play; the single note sounds at the expected pitch/length
```

## Out of scope

- Continuous pitch effects (`009`).
- Volume slide, tremolo, pan, note cut, and volume/pan automation (`010`).
- Sample offsets, retrigger, and delay (`011`).
- Schema 1.3 and `.mmpz` (out of v1 scope).

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] 008.1 Implement period-to-key and detuning math — `KeyOffset=57`, fractional detune, zero-period reuse, clamp warning; pitch tests pass.
- [ ] 008.2 Implement schema 1.2 note XML — attribute order, ordering, static volume, durations; note tests pass.
- [ ] 008.3 Implement inline detune automation — point selection, omission threshold, clamp, XML shape; detune tests pass.
- [ ] 008.4 Implement track note routing and durations — pair routing, monophonic cut, missing-track error; track tests pass.
- [ ] 008.5 Implement tempo automation — static versus automated BPM, ID `2001`, `AUTO Tempo` track; tempo tests pass.
- [ ] 008.6 Implement clip length and trailing silence — bar-rounded length, silent note at `TotalTicks-1`, empty-track case; clip tests pass.
- [ ] 008.7 Wire notes and tempo into `convert` — end-to-end melody, tempo automation, and LMMS checkpoint; CLI melody tests pass.
