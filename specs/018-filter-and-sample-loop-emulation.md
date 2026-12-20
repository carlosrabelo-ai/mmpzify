# 018 — Filter and sample-loop emulation

- Status: `implementing`
- Depends on: `009`, `010`, `011`, `017`

## Goal

A user can hear deterministic emulations of `E0x` LED filtering, `EFx` invert-loop sample mutation, and `9xx` sample offsets that start inside a loop in a converted `.mmp`, using external WAV sample variants.

## Invariants

From [000-constitution.md](000-constitution.md):

- Original `tracker.Sample` values are never mutated.
- Variants are derived samples in `Plan.Variants`, still subject to `MaxSampleVariants` (default 64).
- Output remains `.mmp` schema 1.2 with external WAV files and deterministic naming, ordering, XML, and writes.
- Without `E0x`, `EFx`, or loop-crossing `9xx`, generated plans, WAV names, and XML are unchanged.
- Warnings promote to errors under `--strict`.

Local invariants:

- Variant identity extends from `(channel, sample, offset)` to `(channel, sample, offset, filtered, mutation)`.
- `tracker.Pair`, `tracker.SampleVariant`, and `tracker.Event` carry `Filtered bool` and `Mutation int`; legacy values are `false` and `0`.
- The working sample used by `EFx` is shared per sample index across channels; snapshots taken for notes are immutable.
- `E0x` filter state is sampled at note trigger; it does not rewrite an already emitted `NoteOn`.
- `EFx` mutates a working copy and snapshots it on new `NoteOn` events; it does not retroactively alter sustained notes.
- All sample processing is deterministic floating-point/integer math with no random source or time dependency.

## Behavior

### Variant model, keys, and naming

Extend the common tracker model:

```go
type Pair struct {
    Channel  int
    Sample   int
    Offset   int
    Filtered bool
    Mutation int // per-sample mutation generation; 0 = original/current original snapshot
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

`Event` adds `Filtered bool` and `Mutation int`.

- Sorting order for `UsedPairs`, `Plan.Variants`, tracks, instruments, and IDs is `(Channel, Sample, Offset, Filtered, Mutation)` ascending.
- Distinct variant limit key is `(Sample, Offset, Filtered, Mutation)`. Reusing the same key for another channel does not consume a new slot.
- Instrument/track deduplication key is `(Sample, Offset, Filtered, Mutation)`.
- WAV file naming appends these suffixes to the existing base `<SourceName>_S%02d`:
  1. `_@<offset>` when `Offset > 0`;
  2. `_LPF` when `Filtered` is true;
  3. `_EF%03d` when `Mutation > 0`;
  then `.wav`. Examples: `<SourceName>_S01.wav`, `<SourceName>_S01_@512.wav`, `<SourceName>_S01_LPF.wav`, `<SourceName>_S01_@512_LPF.wav`, `<SourceName>_S01_EF003.wav`, `<SourceName>_S01_@512_LPF_EF003.wav`.
- Variant track names append the same tokens as ` @<offset>`, ` LPF`, and ` EF%03d` separated by single spaces.
- When a new distinct variant would exceed `MaxSampleVariants`, emit `W_SAMPLE_VARIANT_LIMIT` and do not add it:
  - for a filter-only variant, that note uses the unfiltered variant;
  - for a mutation snapshot, that note uses the latest already-created snapshot for that sample (or the original if none) and further `EFx` mutation steps for that sample are disabled while its generation stays at the latest snapshot.

### Sample processing pipeline

For a note on sample `S`:

1. start from the working snapshot of `S` at the event's mutation generation (`Mutation=0` means the original `Project.Samples[S]`);
2. apply the `9xx` offset slicing/loop-preservation rules below;
3. if `Filtered` is true, apply the low-pass filter to the resulting variant;
4. store the result under key `(S, offset, filtered, mutation)`.

`Sample.Length` always stores the variant PCM byte length when the sample is re-encoded; for original/legacy samples the existing length convention is unchanged.

### `E0x` — LED filter emulation

Per-channel state `filterEnabled bool`, default `false`:

- `E0x` at tick 0: `x = param & 0x0F`; `x == 0` sets `filterEnabled = true`; any nonzero `x` sets it `false`.
- No warning is emitted.
- At `NoteOn` creation, `Event.Filtered = state.filterEnabled` (or the channel's latched current filter state at the row/note tick). Toggling the filter later does not change an already emitted `NoteOn`; future notes use the new state.

Filter function (`filterSample(sample Sample) Sample`):

```text
frameSize = (BitDepth / 8) * Channels
rate      = sample.Rate; if rate <= 0 then rate = 8287
cutoff    = 3275.0 Hz
alpha     = 1 - exp(-2*pi*cutoff / rate)
scale     = 127.0 for BitDepth=8, 32767.0 for BitDepth=16
```

For each channel `c = 0..Channels-1` independently:

```text
prev = 0.0
for each frame f in 0..frames-1:
    x = decodePCM(frame f, channel c, BitDepth) / scale   // signed normalized
    y = prev + alpha * (x - prev)
    prev = y
    out = round(y * scale), clamped to signed BitDepth range
    write out in place into the copied PCM at frame f, channel c
```

- Preserve `BitDepth`, `Channels`, `Rate`, `LoopStart`, `LoopLength`, `LoopEnabled`, `Volume`, `Pan`, `Finetune`, `Length` (updated to copied PCM byte length), and hex SHA-256 of the filtered PCM.
- The output is deterministic for a given input; the filter state restarts at zero for each variant.
- Mid-note filter sweeps and continuous filter envelopes are not represented between note events.

### `9xx` — loop-preserving sample offsets

Let `frameBytes = (BitDepth/8) * Channels`, `offsetBytes = xx * 256`, `startByte = (offsetBytes/frameBytes) * frameBytes`, and `frameOffset = startByte/frameBytes`.

- Existing `W_SAMPLE_OFFSET_IGNORED` for no-note cells and `W_SAMPLE_OFFSET_OOB` for offsets at/past PCM length remain.
- `LoopStart` and `LoopLength` are expressed in frames; `LoopEnd = LoopStart + LoopLength`.
- If the sample has no enabled loop (`!LoopEnabled` or `LoopLength <= 0`):
  - copy PCM from `startByte` to the end;
  - `LoopEnabled=false`, `LoopStart=0`, `LoopLength=0`.
- If `LoopEnabled`:
  - If `frameOffset <= LoopStart`: copy PCM from `startByte`; `variant.LoopStart = LoopStart - frameOffset`; keep `LoopLength` and `LoopEnabled=true`.
  - If `frameOffset >= LoopEnd`: copy PCM from `startByte`; disable the loop (`LoopEnabled=false`, `LoopStart=0`, `LoopLength=0`) and emit `W_OFFSET_LOOP_DISABLED` because the loop region is already behind the start position.
  - If `LoopStart < frameOffset < LoopEnd`: preserve the audible loop walk by concatenating the remaining pre-loop tail and the loop region:
    ```text
    prefixBytes = (LoopEnd - frameOffset) * frameBytes
    loopBytes   = LoopLength * frameBytes
    variant.PCM = originalPCM[startByte : LoopEnd*frameBytes]
                + originalPCM[LoopStart*frameBytes : LoopEnd*frameBytes]
    variant.Length = len(variant.PCM)
    variant.LoopEnabled = true
    variant.LoopStart = LoopEnd - frameOffset   // frames; index where the copied loop segment starts
    variant.LoopLength = LoopLength
    ```
    The tail after `LoopEnd` is omitted because the loop never reaches it. No `W_OFFSET_LOOP_DISABLED` warning is emitted in this case.
- `variant.Name` keeps the existing `@<offsetBytes>` form; WAV/track suffixes follow the variant model above.
- Filtering, when also requested, runs after this slicing/loop adjustment.

### `EFx` — invert-loop emulation

`EFx` uses the speed nibble `x = param & 0x0F` and a fixed 16-entry table:

```go
var funkTable = [16]int{0, 5, 6, 7, 8, 10, 11, 13, 16, 19, 22, 26, 32, 43, 64, 128}
```

Per-channel EFx state (persists across rows and notes):

```go
efxSpeed     int // latched x; 0 disables stepping
efxAccumulator int // 0..255
efxCursor    int // frame offset relative to loop start
```

Per-sample shared working state:

```go
workingPCM []byte // copy of original PCM
mutation   int    // generation; increments on every applied inversion step
```

Simulation order in `buildEvents`:

- Process played rows in order. For each row, process ticks `t = 0..speed-1`; at each tick process channels in ascending compact channel index order.
- At row tick 0, an `EFx` cell latches `efxSpeed = x`; tick 0 also performs the first accumulator update for that row. `EF0` disables stepping but preserves `efxAccumulator`, `efxCursor`, and the working sample.
- When a cell has a nonzero instrument, reset that channel's `efxCursor = 0` before processing that row's ticks.
- At each tick for each channel with `efxSpeed > 0`:
  ```text
  efxAccumulator = (efxAccumulator + funkTable[efxSpeed]) & 0xFF
  if efxAccumulator & 0x80 != 0:
      efxAccumulator = 0
      perform one inversion step
  ```
- Inversion step for the channel's resolved sample:
  - if the sample index is invalid or the sample has no enabled loop (`!LoopEnabled` or `LoopLength <= 0`): skip and emit `W_EFX_NO_LOOP` once per channel;
  - otherwise ensure the shared working copy exists; advance `efxCursor = (efxCursor + 1) % LoopLength`; mutate the frame at `LoopStart + efxCursor` in the working PCM by XOR-ing every byte of that frame with `0xFF`; increment the sample's `mutation` generation by 1.
- Shared data: mutation applies to the sample index's working PCM; any channel using that sample observes it.
- Snapshot at note trigger: when a `NoteOn` is created for sample `S`, use the current working snapshot generation for `S` (`Event.Mutation = generation`; `0` when no mutation occurred) and copy the current working PCM into the variant. A note already sustaining keeps its original snapshot; a step while it sustains is heard only on the next `NoteOn` for that sample (or by another channel's later note).
- `EFx` no longer emits `W_EFFECT_UNSUPPORTED`. `E3x` glissando state and `EFx` speed are independent fields.
- `W_EFX_NO_LOOP` is emitted at most once per channel per plan.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `W_OFFSET_LOOP_DISABLED` | WARNING | `9xx` starts at/past the loop end; loop disabled (no longer emitted for the `LoopStart < offset < LoopEnd` concatenation case) |
| `W_EFX_NO_LOOP` | WARNING | `EFx` step on a channel whose current sample has no enabled loop; step skipped |
| `W_SAMPLE_VARIANT_LIMIT` | WARNING | distinct variant limit reached for a filtered or mutation snapshot |
| `W_SAMPLE_OFFSET_OOB` | WARNING | offset at/past PCM end; existing behavior |
| `W_SAMPLE_OFFSET_IGNORED` | WARNING | offset with no note; existing behavior |

`W_EFFECT_UNSUPPORTED` is no longer emitted for `E0x` or `EFx`. Actions of this spec still follow the exit-code rules of `006` and strict promotion.

## Acceptance

Unit tests:

- `mmpzify/internal/lmms/layout_test.go::TestFilterMutationWAVNames`
- `mmpzify/internal/lmms/layout_test.go::TestVariantKeySorting`
- `mmpzify/internal/sequencer/filter_test.go::TestE0xFilterStateAtNote`
- `mmpzify/internal/sequencer/filter_test.go::TestFilterLowPassDeterministic`
- `mmpzify/internal/sequencer/filter_test.go::TestFilterPreservesLoopAndLength`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetLoopConcatPreserved`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetStartAtLoopEndDisabled`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetBeforeLoopStart`
- `mmpzify/internal/sequencer/offset_test.go::TestOffsetLoopConcatWithFilter`
- `mmpzify/internal/sequencer/efx_test.go::TestFunkAccumulatorTable`
- `mmpzify/internal/sequencer/efx_test.go::TestInvertLoopCursorAndComplement`
- `mmpzify/internal/sequencer/efx_test.go::TestEFxNoLoopWarning`
- `mmpzify/internal/sequencer/efx_test.go::TestEFxSharedSampleMutation`
- `mmpzify/internal/sequencer/efx_test.go::TestEFxSnapshotAtNote`
- `mmpzify/internal/sequencer/efx_test.go::TestEFxDisabledKeepsMutation`
- `mmpzify/internal/sequencer/efx_test.go::TestEFxVariantLimitFallback`

Integration tests:

- `mmpzify/internal/cli/filter_loop_test.go::TestFilterProject`
- `mmpzify/internal/cli/filter_loop_test.go::TestEFxProject`
- `mmpzify/internal/cli/filter_loop_test.go::TestLoopOffsetProject`
- `mmpzify/internal/cli/filter_loop_test.go::TestStrictEFxNoLoop`

Fixture:

- `testdata/mod/effects_filter_loop.mod` — exercises `E00`/`E01`, `EF4`/`EF8`, a loop with `9xx` offset inside the loop, and a second channel reusing the mutated sample.

Human checkpoint:

```bash
make build
./bin/mmpzify convert testdata/mod/effects_filter_loop.mod --output build/filter_loop.mmp
# open build/filter_loop.mmp in LMMS:
# - filtered track uses *_LPF.wav
# - offset track keeps its loop without W_OFFSET_LOOP_DISABLED
# - EFx snapshots use *_EFnnn.wav and mutate the shared sample
```

## Out of scope

- Retroactively filtering or mutating a sustained note between its start and end (requires offline audio rendering).
- Exact Amiga LED-filter analog response; the specified two-state digital low-pass is the project's deterministic emulation.
- S3M stereo/16-bit variants (`019`) and S3M effect extensions (`020`).
- Changing the 64-variant default limit or schema 1.2 XML.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 018.1 Extend variant identity and naming with filter/mutation keys — model fields, sort/dedup keys, WAV/track suffixes, and legacy output unchanged; layout tests pass.
- [x] 018.2 Implement `E0x` filtered sample variants — filter state, deterministic low-pass, variant selection at notes, warning retirement, and filter tests pass.
- [ ] 018.3 Implement loop-preserving `9xx` offsets — frame conversion, concat tail+loop variant, past-loop-end disable warning, filter ordering; offset tests pass.
- [ ] 018.4 Implement `EFx` invert-loop working snapshots — funk table/accumulator, cursor complement, shared mutation, snapshot-at-note, no-loop and variant-limit behavior; EFx tests pass.
- [ ] 018.5 Add `effects_filter_loop.mod` and end-to-end convert coverage — CLI filter/EFx/loop-offset tests pass and the LMMS checkpoint confirms variants.
- [ ] 018.6 Update `README.md` and `README-PT.md` for filter, invert-loop, and loop-offset emulation — English/Portuguese sections match and record the note-trigger approximation.
