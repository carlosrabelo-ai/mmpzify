# Spec index

mmpzify (Go CLI that converts ProTracker MOD and ScreamTracker III S3M modules into LMMS `.mmp` projects) is defined by the specs in this directory. There is no checklist beside them.

Specs start as `draft`. Refine the text until it is stable. No source or test is added while a spec is `draft`.

When implementation opens, follow numeric order. One spec is `implementing` at a time. Inside it, implement the first unchecked task and stop. The next task starts only when work on it is opened. Prefer one git commit per task.

Task boxes live in the spec file, not here.

| Status | Meaning |
| --- | --- |
| `draft` | Text is in the tree and still being refined. Do not implement. |
| `specified` | Text is accepted. Still do not implement until it moves to `implementing`. |
| `implementing` | The one open spec. Its first unchecked task is the only work in progress. |
| `done` | Every task in that file is checked and its tests pass. |

## Order

`000` → `001` → `002` → … → `020`.

Gates:

- `001` establishes the Go CLI entry point and command vocabulary before feature specs.
- `002` provides the Go build, test, and quality harness before feature work.
- `003`, `004`, and `005` establish the full MOD parse and sequencing pipeline before LMMS export.
- `006`–`011` ship the first LMMS export line incrementally: XML writer/convert skeleton, external samples and tracks, notes/tempo, pitch effects, volume/pan effects, and offsets/retrigger/delay.
- `012` writes the bilingual user documentation once the v1 command surface is final.
- `013`–`014` extend MOD coverage to 15-sample modules and multi-file conversion.
- `015` adds ScreamTracker III (S3M) input on top of the completed MOD/plan/export pipeline.
- `016` corrects corpus diagnostics: unreachable-pattern warnings and multi-file input attribution.
- `017`–`018` complete MOD effect emulation: glissando/waveforms/jump/volume semantics, then filter/invert-loop/loop-offset sample variants.
- `019`–`020` extend S3M support: 16-bit/stereo samples, initial channel panning, and additional effect commands.

## Specs

| Id | Status | Depends on | Spec |
| --- | --- | --- | --- |
| 000 | `done` | none | [Constitution](000-constitution.md) |
| 001 | `done` | 000 | [Foundation](001-foundation.md) |
| 002 | `done` | 001 | [Test infrastructure](002-test-infrastructure.md) |
| 003 | `done` | 001, 002 | [MOD header and inspection](003-mod-header-and-inspect.md) |
| 004 | `done` | 003 | [MOD patterns and PCM](004-mod-patterns-and-pcm.md) |
| 005 | `done` | 004 | [Sequence plan and tempo](005-sequence-plan-and-tempo.md) |
| 006 | `done` | 002, 005 | [LMMS project and convert](006-lmms-project-and-convert.md) |
| 007 | `done` | 006 | [Samples and instrument tracks](007-samples-and-instrument-tracks.md) |
| 008 | `done` | 007 | [Notes and tempo](008-notes-and-tempo.md) |
| 009 | `done` | 008 | [Pitch effects](009-pitch-effects.md) |
| 010 | `done` | 009 | [Volume and pan effects](010-volume-and-pan-effects.md) |
| 011 | `done` | 010 | [Sample offsets, retrigger, and delay](011-sample-offsets-retrigger-delay.md) |
| 012 | `done` | 002, 011 | [Documentation](012-documentation.md) |
| 013 | `done` | 003, 004, 006, 011, 012 | [15-sample SoundTracker MOD](013-15-sample-soundtracker.md) |
| 014 | `done` | 013 | [Multi-file convert](014-multi-file-convert.md) |
| 015 | `implementing` | 006, 008, 010, 011, 012, 014 | [ScreamTracker III input](015-s3m-input.md) |
| 016 | `specified` | 004, 013, 014, 015 | [Diagnostic scope and attribution](016-diagnostic-scope-and-attribution.md) |
| 017 | `specified` | 009, 010, 011 | [Remaining MOD effect semantics](017-remaining-mod-effects.md) |
| 018 | `specified` | 009, 010, 011, 017 | [Filter and sample-loop emulation](018-filter-and-sample-loop-emulation.md) |
| 019 | `specified` | 015, 018 | [S3M sample and channel extensions](019-s3m-sample-and-channel-extensions.md) |
| 020 | `specified` | 015, 017, 018, 019 | [Extended S3M effects](020-s3m-extended-effects.md) |
