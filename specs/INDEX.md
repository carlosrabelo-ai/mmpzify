# Spec index

mmpzify (Go CLI that converts ProTracker 31-sample MOD modules into LMMS `.mmp` projects, first version) is defined by the specs in this directory. There is no checklist beside them.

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

`000` → `001` → `002` → … → `012`.

Gates:

- `001` establishes the Go CLI entry point and command vocabulary before feature specs.
- `002` provides the Go build, test, and quality harness before feature work.
- `003`, `004`, and `005` establish the full MOD parse and sequencing pipeline before LMMS export.
- `006`–`011` ship the first LMMS export line incrementally: XML writer/convert skeleton, external samples and tracks, notes/tempo, pitch effects, volume/pan effects, and offsets/retrigger/delay.
- `012` writes the bilingual user documentation once the v1 command surface is final.

## Specs

| Id | Status | Depends on | Spec |
| --- | --- | --- | --- |
| 000 | `done` | none | [Constitution](000-constitution.md) |
| 001 | `implementing` | 000 | [Foundation](001-foundation.md) |
| 002 | `specified` | 001 | [Test infrastructure](002-test-infrastructure.md) |
| 003 | `specified` | 001, 002 | [MOD header and inspection](003-mod-header-and-inspect.md) |
| 004 | `specified` | 003 | [MOD patterns and PCM](004-mod-patterns-and-pcm.md) |
| 005 | `specified` | 004 | [Sequence plan and tempo](005-sequence-plan-and-tempo.md) |
| 006 | `specified` | 002, 005 | [LMMS project and convert](006-lmms-project-and-convert.md) |
| 007 | `specified` | 006 | [Samples and instrument tracks](007-samples-and-instrument-tracks.md) |
| 008 | `specified` | 007 | [Notes and tempo](008-notes-and-tempo.md) |
| 009 | `specified` | 008 | [Pitch effects](009-pitch-effects.md) |
| 010 | `specified` | 009 | [Volume and pan effects](010-volume-and-pan-effects.md) |
| 011 | `specified` | 010 | [Sample offsets, retrigger, and delay](011-sample-offsets-retrigger-delay.md) |
| 012 | `specified` | 002, 011 | [Documentation](012-documentation.md) |
