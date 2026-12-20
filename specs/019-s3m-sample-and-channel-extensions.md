# 019 — S3M sample and channel extensions

- Status: `implementing`
- Depends on: `015`, `018`

## Goal

A user can inspect, plan, and convert S3M modules that use 16-bit and/or stereo PCM samples and whose channels are assigned to left/right stereo positions by `channelSettings`.

## Invariants

From [000-constitution.md](000-constitution.md):

- Output remains `.mmp` schema 1.2 with external 16-bit little-endian PCM WAV files and absolute paths.
- `tracker.Sample.PCM` is always signed, interleaved PCM in the bit depth and channel count recorded in `BitDepth` and `Channels`.
- `wav.Encode` already supports 8/16-bit mono/stereo samples; no WAV format changes are introduced.
- All S3M fields remain little-endian; strict promotion, diagnostics, exit codes, determinism, and atomic writes are unchanged.
- Existing S3M mono 8-bit output and MOD output remain byte-identical.

Local invariants:

- S3M stereo sample data is planar in the file (left channel bytes, then right channel bytes) and interleaved in `tracker.Sample.PCM`.
- S3M 16-bit sample data is little-endian and signed (`sampleType=1`) or unsigned (`sampleType=2`, unknown value is rejected by `015`).
- `LoopStart` and `LoopLength` are stored in frames (per-channel sample frames), as defined by the common model.
- `Project.ChannelPan` is a new optional slice of LMMS pan values `-100..100`; `nil` means every channel starts at center (`0`). MOD parsers leave it `nil`.
- S3M `channelSettings` values `0..7` map to pan `-100` and `8..15` map to pan `+100` for active channels.
- Explicit S3M panning effects override the initial value from that point onward.

## Behavior

### Extended PCM layout

Existing `015` instrument rules remain in force except that `flags` bits 1 (stereo) and 2 (16-bit) are now supported. `pack != 0` still fails with `E_UNSUPPORTED_S3M_SAMPLE`.

For a type-1 instrument:

```text
bytesPerSample = 1 (8-bit) or 2 (16-bit)
channels       = 1 (stereo flag clear) or 2 (stereo flag set)
channelBytes   = length & 0xFFFF          // bytes per channel as stored in the file
frames         = channelBytes / bytesPerSample
filePCMBytes   = channelBytes * channels
```

- If `channelBytes` is not divisible by `bytesPerSample`, use `frames = channelBytes / bytesPerSample` (floor), ignore the odd trailing byte(s), and emit `W_SAMPLE_TRUNCATED` once for that sample.
- Read `filePCMBytes` bytes starting at sample data offset `((ptrDataH<<16)|ptrDataL)*16`:
  - if the file ends early, copy available bytes, zero-pad the remainder to `filePCMBytes`, emit `W_SAMPLE_TRUNCATED` at the available end; under `Strict`, emit `E_TRUNCATED_SAMPLES` and fail parsing;
  - if the sample offset is past the file end, all bytes are zero and `W_SAMPLE_TRUNCATED` is emitted (unless length is zero).
- De-planarize and interleave:

```text
for frame f in 0..frames-1:
    for channel c in 0..channels-1:
        byteOffset = c*channelBytes + f*bytesPerSample
        value = little-endian sample at filePCM[byteOffset : +bytesPerSample]
        if sampleType == 2:                     // unsigned -> signed
            8-bit:  value ^= 0x80
            16-bit: value ^= 0x8000
        write little-endian signed value into PCM[(f*channels + c)*bytesPerSample : +bytesPerSample]
```

- `Sample.PCM` has length `frames * bytesPerSample * channels`.
- `Sample.Length = len(PCM)` (bytes of interleaved signed PCM).
- `Sample.BitDepth` is `8` or `16`; `Sample.Channels` is `1` or `2`; `Sample.Rate` remains `c2spd` (`0 -> 8363`); `Sample.SHA256` is the hex SHA-256 of `Sample.PCM`.
- Loop fields:
  - `loopStartFrames = rawLoopStart / bytesPerSample`, `loopEndFrames = rawLoopEnd / bytesPerSample`;
  - if the loop flag (`flags&1`) is clear or `loopEndFrames <= loopStartFrames`: disabled (`LoopEnabled=false`, `LoopStart=0`, `LoopLength=0`);
  - if `loopStartFrames >= frames`: disable loop and emit `W_LOOP_CLAMPED`;
  - otherwise clamp `loopEndFrames` to `frames` (emit `W_LOOP_CLAMPED` if clamped) and store `LoopStart=loopStartFrames`, `LoopLength=loopEndFrames-loopStartFrames`, `LoopEnabled=true`.
- Mono 8-bit signed/unsigned samples produce the same values as `015` (length, PCM, loop, SHA-256).
- Filtering in `018` and offset slicing in `011`/`018` operate on frames/bytes using the new bit depth and channel count; `9xx` offsets convert `offsetBytes` to a frame boundary by flooring to `frameBytes = bytesPerSample*channels`.

### Initial channel panning

Add to `tracker.Project`:

```go
ChannelPan []int // optional per-channel LMMS pan -100..100; nil = all zero
```

- MOD 31-sample and 15-sample parsers leave `ChannelPan` nil.
- S3M parsing keeps the active-channel compaction from `015`. For each active channel in ascending original index:
  - `channelSettings[i]` value `0..7` → `ChannelPan[compact] = -100`;
  - value `8..15` → `ChannelPan[compact] = +100`.
- `Project.ChannelPan` has len `Project.Channels` when populated; values are clamped to `-100..100` by the sequencer when read.

Sequencer initialization:

- `newChannelState(channel)` receives the project's initial pan: if `channel < len(project.ChannelPan)` use `project.ChannelPan[channel]`, otherwise `0`.
- The initial pan is the value used by a `NoteOn` created before any explicit pan effect and by `EventSetPan` when an explicit pan arrives; static notes write this pan.
- An explicit `8xx`, `E8x`, S3M `Xxx`, or panic slide updates the state and overrides the initial pan for that channel from that point onward.
- MOD projects with `ChannelPan == nil` keep pan `0` and all existing pan tests/output unchanged.

### `inspect` and end-to-end output

- `inspect` human sample lines keep the existing fields (`name`, `length`, `volume`, `finetune`, `loop`, `sha256`); `loop=<start>+<length>` prints the loop fields converted back to bytes per channel: `LoopStart*bytesPerSample` and `LoopLength*bytesPerSample` (unchanged for 8-bit mono).
- `inspect` JSON keeps the same object keys (`format`, `magic`, `channels`, `song_length`, `orders`, `patterns`, `samples`).
- `plan` uses the initial pan values and the extended PCM durations; JSON schema stays `005`/`015`.
- `convert` writes 8-bit or 16-bit mono/stereo data converted by `wav.Encode` to 16-bit little-endian PCM WAV at `Sample.Rate` or `--wav-rate`; WAV naming, track layout, overwrite, and atomic rules from `007`–`018` apply unchanged.
- `--assume-channels` remains ignored for S3M.

### Diagnostics

| Code | Severity | Condition |
| --- | --- | --- |
| `E_UNSUPPORTED_S3M_SAMPLE` | ERROR | now only `pack != 0`; stereo/16-bit flags are accepted |
| `W_SAMPLE_TRUNCATED` / `E_TRUNCATED_SAMPLES` | WARNING / ERROR | file data shorter than `filePCMBytes` or odd `bytesPerSample` remainder |
| `W_LOOP_CLAMPED` | WARNING | loop start/end outside `0..frames` |
| `W_VOLUME_CLAMPED` | WARNING | existing instrument volume clamp |
| `W_UNSUPPORTED_S3M_CHANNEL` | WARNING | existing Adlib channel skip |

No new diagnostic codes are introduced.

## Acceptance

Unit tests:

- `mmpzify/internal/s3m/sample_extended_test.go::TestSample16BitSigned`
- `mmpzify/internal/s3m/sample_extended_test.go::TestSample16BitUnsigned`
- `mmpzify/internal/s3m/sample_extended_test.go::TestSampleStereo8`
- `mmpzify/internal/s3m/sample_extended_test.go::TestSampleStereo16`
- `mmpzify/internal/s3m/sample_extended_test.go::TestSampleLoopFramesExtended`
- `mmpzify/internal/s3m/sample_extended_test.go::TestSampleTruncatedExtended`
- `mmpzify/internal/s3m/sample_extended_test.go::TestSampleOddLength`
- `mmpzify/internal/s3m/detect_test.go::TestChannelPanFromSettings`
- `mmpzify/internal/sequencer/pan_test.go::TestInitialChannelPan`
- `mmpzify/internal/sequencer/pan_test.go::TestModChannelPanNil`
- `mmpzify/internal/sequencer/pan_test.go::TestExplicitPanOverridesInitial`

CLI tests:

- `mmpzify/internal/cli/s3m_extended_test.go::TestInspectS3M16Stereo`
- `mmpzify/internal/cli/s3m_extended_test.go::TestPlanS3MInitialPan`
- `mmpzify/internal/cli/s3m_extended_test.go::TestConvertS3M16StereoWAV`
- `mmpzify/internal/cli/s3m_extended_test.go::TestConvertS3MInitialPan`
- `mmpzify/internal/cli/s3m_extended_test.go::TestS3MUnsupportedPackStillFails`

Fixtures:

- `testdata/s3m/stereo16.s3m` — S3M with two active channels assigned one left and one right in `channelSettings`, one 16-bit signed mono instrument, one 8-bit unsigned stereo instrument, a loop, and a short packed pattern.
- Existing `testdata/s3m/one_sample.s3m` and MOD fixtures lock unchanged legacy output.

Human checkpoint:

```bash
make build
./bin/mmpzify inspect testdata/s3m/stereo16.s3m
./bin/mmpzify convert testdata/s3m/stereo16.s3m --output build/stereo16.mmp
# open build/stereo16.mmp in LMMS: channels are hard-left/hard-right,
# stereo sample plays both sides, 16-bit sample matches its rate
```

## Out of scope

- DP30ADPCM (`pack != 0`) remains `E_UNSUPPORTED_S3M_SAMPLE`.
- OPL/Adlib instrument synthesis and channels `16..127`.
- S3M command/effect extensions (`020`).
- Surround panning `XA4`, channel panning slides, and master-volume automation.
- Changing `wav.Encode` or schema 1.2 XML attributes.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 019.1 Implement S3M 16-bit and stereo PCM extraction — flags, planar-to-interleaved conversion, signed/unsigned conversion, frame loops, truncation/odd-length warnings, SHA-256; extended sample tests pass.
- [x] 019.2 Implement `Project.ChannelPan` and S3M initial channel panning — settings `0..7/8..15` mapping, sequencer initial pan, MOD nil compatibility, explicit pan override; pan/detect tests pass.
- [x] 019.3 Add the `stereo16.s3m` fixture and CLI coverage — inspect loop-byte output, plan initial pan, convert 16-bit/stereo WAVs, and remaining pack rejection; CLI tests pass.
- [ ] 019.4 Update `README.md` and `README-PT.md` for extended S3M samples and initial channel panning — English/Portuguese sections match.
