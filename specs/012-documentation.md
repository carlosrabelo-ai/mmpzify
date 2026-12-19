# 012 — Documentation

- Status: `done`
- Depends on: `002`, `011`

## Goal

A reader can open `README.md` or `README-PT.md` and find an accurate, complete description of the v1 MOD-to-`.mmp` CLI, its limitations, build/test workflow, flags, and exit codes.

## Invariants

From [000-constitution.md](000-constitution.md):

- `README.md` is written in English; `README-PT.md` is written in Brazilian Portuguese.
- Documentation lists only features implemented by specs `001`–`011`; out-of-scope features are described only as limitations.
- Version text matches `mmpzify 0.1.0`.
- CLI commands, flag names, defaults, and exit codes match the constitution and feature specs.
- Documentation uses only project-local references and does not point to external repositories.

Local invariants:

- Both READMEs have matching section order and matching code blocks/flags.
- No feature beyond MOD input, `.mmp` schema 1.2 output, and external WAV samples is described as supported.
- Build/test instructions match `Makefile` targets from `002`.

## Behavior

### `README.md`

Required sections in order:

1. `# mmpzify` — one-line description: a Go CLI that converts 31-sample ProTracker MOD files into LMMS `.mmp` (schema 1.2) projects with external 16-bit WAV samples.
2. `## Highlights` — concise bullets for:
   - 31-sample ProTracker MOD input;
   - LMMS schema 1.2 `.mmp` output and external 16-bit PCM WAV samples;
   - notes, tempo, sample loops, volume, pan, pitch effects, sample offsets, retrigger, and note delay;
   - `inspect` and `plan` debugging commands;
   - deterministic XML and atomic output writes;
   - stable diagnostic codes and exit codes.
3. `## Requirements` — Go 1.23+, GNU Make, and LMMS 1.2.2+ only for optional playback checks.
4. `## Build and Test` — command block containing `make build`, `make test`, and `make quality`; mention `bin/mmpzify`, `make install`, and `make uninstall`.
5. `## Supported Inputs and Limitations` — table with the supported MOD magic list from `003` and explicit limitations:
   - `FLT8` is rejected; 15-sample SoundTracker support is documented by [`013`](013-15-sample-soundtracker.md);
   - MED, DigiBooster, Sonic Arranger, synth/chip formats, XM, S3M, IT are unsupported;
   - output is `.mmp` schema 1.2 only (no `.mmpz`, no schema 1.3, no embedded samples);
   - positional multi-file `convert` and its per-file output example are added by [`014`](014-multi-file-convert.md); directory batch mode is not supported;
   - unsupported effects and out-of-range values are reported as diagnostics.
6. `## CLI Usage` — examples matching `001`/`003`/`005`/`006`/`007`/`011`:
   ```bash
   ./bin/mmpzify --version
   ./bin/mmpzify inspect testdata/mod/one_sample.mod
   ./bin/mmpzify plan testdata/mod/one_sample.mod
   ./bin/mmpzify convert testdata/mod/one_sample.mod
   ./bin/mmpzify convert testdata/mod/one_sample.mod --output build/song.mmp
   ```
   Include:
   - default output rule `<input dir>/<stem>/<stem>.mmp` inside a folder named after the input stem;
   - default sample directory: the default output folder (`<input dir>/<stem>/`) when `--output` is omitted, otherwise `<output stem>.samples`;
   - a flag table with every flag from `000` (`--output`/`-o`, `--sample-dir`, `--wav-rate`, `--interp`, `--assume-channels`, `--dxx-wrap`, `--max-rows`, `--strict`, `--json`, `--overwrite`);
   - an exit-code table (`0`, `2`, `3`, `4`, `5`, `7`) with the meanings from `000`.
7. `## LMMS Compatibility` — schema 1.2 works in LMMS 1.2.2+; external WAV paths are absolute; manual open/play check.
8. `## Development` — project layout tree from `000`, `specs/` pointer (`INDEX.md`, `000-constitution.md`), and test commands `go test ./...` and `make quality`.
9. `## License` — MIT reference to `LICENSE`.

### `README-PT.md`

- Mirror every section of `README.md` in Brazilian Portuguese, in the same order, with identical commands, flags, file names, exit codes, and code blocks.
- Headings: `# mmpzify`, `## Destaques`, `## Requisitos`, `## Build e Testes`, `## Entradas Suportadas e Limitações`, `## Uso da CLI`, `## Compatibilidade com LMMS`, `## Desenvolvimento`, `## Licença`.
- Do not add features or flags that are absent from `README.md`.

## Acceptance

Human checkpoint (documentation review; no Go test is added by this spec):

```bash
make build
./bin/mmpzify --help
# README.md and README-PT.md list the same commands, flags, defaults, and exit codes as --help
```

File checks:

- `README.md` and `README-PT.md` exist at the repository root.
- Every section heading listed in Behavior is present in both files in the same order.
- `README.md` is English-only; `README-PT.md` is Portuguese-only outside code blocks and technical identifiers.
- Both files mention `schema 1.2`, `.mmp`, MOD-only input, and the exit codes `0`, `2`, `3`, `4`, `5`, `7`.
- Both files list every flag from `000`: `--output`/`-o`, `--sample-dir`, `--wav-rate`, `--interp`, `--assume-channels`, `--dxx-wrap`, `--max-rows`, `--strict`, `--json`, `--overwrite`.
- No file describes `.mmpz`, schema 1.3, embedded samples, or directory batch conversion as supported; positional multi-file convert is documented by [`014`](014-multi-file-convert.md).

## Out of scope

- Additional `docs/` pages.
- Changes to code, tests, or build scripts.
- Debian packaging and non-v1 features.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [x] 012.1 Write `README.md` — all required sections, flags, exit codes, limitations, and commands from the v1 specs.
- [x] 012.2 Write `README-PT.md` — full Brazilian Portuguese mirror with identical commands, flags, and tables.
- [x] 012.3 Verify documented commands against the built binary — run `make build`, `--help`, `inspect`, `plan`, and `convert` examples; correct any drift in both READMEs.
