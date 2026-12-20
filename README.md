# mmpzify

A Go CLI that converts 31-sample ProTracker MOD, 4-channel 15-sample SoundTracker MOD, and ScreamTracker III (S3M) modules into LMMS `.mmp` (schema 1.2) projects with external 16-bit WAV samples.

## Highlights

- 31-sample ProTracker MOD, 4-channel 15-sample SoundTracker MOD, and ScreamTracker III (S3M) input, including 16-bit/stereo S3M samples and initial left/right channel panning.
- LMMS schema 1.2 `.mmp` output with external 16-bit PCM WAV samples.
- Notes, tempo automation, sample loops, volume and pan automation, pitch effects (including arpeggio, portamento with glissando, vibrato/tremolo waveforms, and finetune), sample offsets, retrigger, and note delay.
- Deterministic handling of dual-nibble volume slides and multiple jump effects; warnings are emitted only for unsupported effects and out-of-range data.
- Deterministic `E0x` LED-filter emulation and `EFx` invert-loop snapshots as external sample variants, plus loop-preserving `9xx` offsets.
- `inspect` and `plan` debugging commands.
- Deterministic XML and atomic output writes.
- Stable diagnostic codes and exit codes.

## Requirements

- Go 1.23+
- GNU Make
- LMMS 1.2.2+ only for optional playback checks

## Build and Test

```bash
make build
make build-linux
make build-windows
make test
make quality
```

`make build` builds both executables: Linux amd64 at `bin/mmpzify` and Windows amd64 at `bin/mmpzify.exe`. `make build-linux` and `make build-windows` build each target individually. `make install` installs `bin/mmpzify` to `~/.local/bin`, and `make uninstall` removes the installed binary.

The **Build and release binaries** GitHub Actions workflow can be started manually from the Actions tab (`workflow_dispatch`), publishes `mmpzify-linux-amd64` and `mmpzify-windows-amd64` artifacts, and creates or updates the `v<version>` GitHub release with both executables.

## Supported Inputs and Limitations

Supported inputs:

- 31-sample ProTracker MOD files with these format magic values and channel counts:

| Magic | Channels |
| --- | ---: |
| `M.K.`, `M!K!`, `M&K!`, `N.T.`, `4CHN`, `FLT4` | 4 |
| `6CHN` | 6 |
| `8CHN`, `CD81`, `OKTA`, `OCTA` | 8 |
| `TDZ1`, `TDZ2`, `TDZ3` | 1, 2, 3 |
| `<d>CHN` (`d` is `1`..`9`) | `d` |
| `<dd>CH` or `<dd>CN` (`dd` is `10`..`32`) | `dd` |

- 15-sample SoundTracker MOD files: 4 channels, 15 samples, no format magic, 64 rows per pattern.
- ScreamTracker III (S3M) modules, detected by content (`0x1A`/`0x10` header bytes and `SCRM` signature at `0x2C`) regardless of filename extension: packed patterns, order lists, unpacked 8-bit and 16-bit mono/stereo PCM samples (de-planarized and interleaved), initial channel left/right panning from `channelSettings` (`0..7` left, `8..15` right), and effects `A`/`B`/`C`/`D`/`E`/`F`/`G`/`H`/`I`/`J`/`K`/`L`/`O`/`Q`/`R`/`S`/`T`/`U`/`X`, with `S1x`/`S3x`/`S4x`/`S8x`/`SCx`/`SDx` special sub-commands.

Limitations:

- `FLT8` split layouts are rejected.
- 15-sample SoundTracker support covers the 4-channel layout only; other 15-sample channel counts are unsupported (`--assume-channels` remains a CLI override).
- MED, DigiBooster, Sonic Arranger, synth/chip formats, XM, and IT are unsupported.
- S3M support covers unpacked 8-bit and 16-bit mono/stereo PCM samples, active PCM channels, and initial channel panning; OPL/Adlib instruments are skipped with a warning, Adlib channel settings are ignored with a warning, DP30ADPCM samples are rejected (`E_UNSUPPORTED_S3M_SAMPLE`), and S3M `M`/`N` (channel volume/slide), `P` (panning slide), `V`/`W` (global volume/slide), `Y` (panbrello), `Z` (MIDI macro) commands plus `S0x`/`S2x`/`S5x`/`S6x`/`S9x`/`SAx`/`SBx`/`SEx`/`SFx` sub-commands are reported as warnings.
- Output is `.mmp` schema 1.2 only: no `.mmpz`, no schema 1.3, and no embedded samples.
- `convert` accepts one or more positional input files (for example a shell-expanded glob), but directory scanning, recursive traversal, output-directory batch mode, parallel jobs, watch mode, and dry-run are not supported.
- Unsupported effects and out-of-range values are reported as diagnostics; implemented MOD effects (glissando, vibrato/tremolo waveforms, dual-nibble volume slides, and multiple jumps on a row) are applied without those warnings.
- `E0x` filter and `EFx` invert-loop emulation use sample variants sampled at note triggers (3275 Hz low-pass; invert-loop mutations are snapshotted per note): sustained notes are not retroactively filtered or mutated until the next note. `9xx` offsets inside a loop preserve playback by concatenating the remaining tail and the loop region.

## CLI Usage

```bash
./bin/mmpzify --version
./bin/mmpzify --help
./bin/mmpzify inspect testdata/mod/one_sample.mod
./bin/mmpzify plan testdata/mod/one_sample.mod
./bin/mmpzify convert testdata/mod/one_sample.mod
./bin/mmpzify convert testdata/mod/one_sample.mod --output build/song.mmp
./bin/mmpzify inspect testdata/mod/fifteen_sample.mod
./bin/mmpzify plan testdata/mod/fifteen_sample.mod
./bin/mmpzify convert testdata/mod/fifteen_sample.mod --output build/fifteen.mmp
./bin/mmpzify inspect testdata/s3m/one_sample.s3m
./bin/mmpzify plan testdata/s3m/one_sample.s3m
./bin/mmpzify convert testdata/s3m/one_sample.s3m --output build/s3m.mmp
./bin/mmpzify convert ~/mod/*.mod --overwrite
```

- Default output rule: `<input dir>/<stem>/<stem>.mmp`, inside a folder named after the input stem.
- Default sample directory: that output folder when `--output` is omitted, so WAVs sit directly beside the `.mmp`; with explicit `--output`, `<output stem>.samples`.
- `convert` accepts one or more input files and processes them in argument order; shell globs such as `~/mod/*.mod` are expanded by the shell before `mmpzify` runs.
- With multiple inputs, each input uses its own default output folder, with WAVs directly inside it. `--sample-dir` applies to all inputs, and `--overwrite` applies per input.
- `--output`/`-o` is valid only with a single input; with multiple inputs it fails with `mmpzify: --output requires a single input` and exit `2`.
- A per-input failure does not stop remaining inputs; the process exits with the code of the first failed input. Usage errors exit `2` before writing any file.
- Human output prints one four-line summary block per successful input; `--json` prints one JSON object per successful input, one per line.
- `./bin/mmpzify --version` prints `mmpzify 0.1.0`, and `./bin/mmpzify --help` prints usage and flags.

Flags:

| Flag | Default | Meaning |
| --- | --- | --- |
| `--output`, `-o <path>` | `<input dir>/<stem>/<stem>.mmp` | Output `.mmp` path (single input only) |
| `--sample-dir <dir>` | default output folder, or `<output stem>.samples` with `--output` | Shared external WAV directory for all inputs |
| `--wav-rate <hz>` | `0` | Override WAV sample rate (`0` uses the sample rate) |
| `--interp 0\|1\|2` | `1` | AFP interpolation mode |
| `--assume-channels N` | `0` | Override MOD channel count (`1..32`); ignored for S3M |
| `--dxx-wrap` | off | Wrap `Dxx` on the last order to order 0 |
| `--max-rows N` | `1000000` | Sequencer row safety limit |
| `--strict` | off | Promote warnings to errors |
| `--json` | off | Print machine-readable output |
| `--overwrite` | off | Replace an existing output or sample file |

Exit codes:

| Code | Meaning |
| ---: | --- |
| `0` | Success |
| `2` | Invalid usage or arguments |
| `3` | Input missing or unreadable |
| `4` | Parse or sequencing error (including strict-promoted warnings) |
| `5` | Export or write error |
| `7` | Safety limit exceeded (`E_INPUT_TOO_LARGE`, `E_ROW_LIMIT`, `E_XML_TOO_LARGE`) |

## LMMS Compatibility

Schema 1.2 projects work in LMMS 1.2.2 or newer. External WAV paths are written as absolute paths. Open the generated `.mmp` manually in LMMS and press play to check playback.

## Development

Project layout:

```text
.
├── go.mod
├── Makefile
├── .make/
├── bin/
├── LICENSE
├── mmpzify/
│   ├── cmd/mmpzify/main.go
│   └── internal/
│       ├── cli/
│       ├── tracker/
│       ├── mod/
│       ├── s3m/
│       ├── sequencer/
│       ├── lmms/
│       ├── wav/
│       ├── diag/
│       ├── textcodec/
│       └── version/
├── testdata/
│   ├── mod/
│   └── s3m/
├── specs/
│   ├── INDEX.md
│   └── 000-constitution.md
├── README.md
└── README-PT.md
```

The specification suite lives in `specs/`; start with `specs/INDEX.md` and `specs/000-constitution.md`.

```bash
go test ./...
make quality
```

## License

MIT License. See [LICENSE](LICENSE).
