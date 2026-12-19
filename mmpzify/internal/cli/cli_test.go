package cli

import (
	"bytes"
	"testing"
)

func TestVersion(t *testing.T) {
	const want = "mmpzify 0.1.0\n"

	if got := VersionText(); got != want {
		t.Fatalf("VersionText() = %q, want %q", got, want)
	}
	if got := VersionText(); got != want {
		t.Fatalf("repeated VersionText() = %q, want %q", got, want)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run(--version) = %d, want 0", code)
	}
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestHelp(t *testing.T) {
	const wantHelp = `Usage: mmpzify <command> [options]

Commands:
  inspect <file>       Print MOD header and sample summary
  plan <file>          Print flattened order, tempo, and events
  convert <file>...    Convert one or more MOD files to .mmp
  --version            Print version
  --help               Print this help

Options:
  --output, -o <path>      Output .mmp path (default: <input dir>/<stem>/<stem>.mmp)
  --sample-dir <dir>       External WAV directory (default: output folder; explicit --output uses <output stem>.samples)
  --wav-rate <hz>          Override external WAV sample rate (0 = sample rate)
  --interp 0|1|2           AFP interpolation mode (default: 1)
  --assume-channels N      Override MOD channel count (1..32)
  --dxx-wrap               Wrap Dxx on the last order to order 0
  --max-rows N             Sequencer row safety limit (default: 1000000)
  --strict                 Promote warnings to errors
  --json                   Print machine-readable output
  --overwrite              Replace an existing output or sample file

Examples:
  mmpzify inspect song.mod
  mmpzify plan song.mod
  mmpzify convert song.mod
  mmpzify convert song.mod --output build/song.mmp
`

	if got := HelpText(); got != wantHelp {
		t.Fatalf("HelpText() = %q, want %q", got, wantHelp)
	}
	if got := HelpText(); got != wantHelp {
		t.Fatalf("repeated HelpText() = %q, want %q", got, wantHelp)
	}

	for _, args := range [][]string{{"--help"}, {}} {
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("run(%v) = %d, want 0", args, code)
		}
		if stdout.String() != wantHelp {
			t.Fatalf("run(%v) stdout = %q, want help text", args, stdout.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("run(%v) stderr = %q, want empty", args, stderr.String())
		}
	}
}

func TestUnknownArgument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--unknown"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run(--unknown) = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	const wantStderr = "mmpzify: unknown argument: --unknown\n"
	if stderr.String() != wantStderr {
		t.Fatalf("stderr = %q, want %q", stderr.String(), wantStderr)
	}
}

func TestCLIDispatch(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"version", []string{"--version"}, 0, VersionText(), ""},
		{"help", []string{"--help"}, 0, HelpText(), ""},
		{"no arguments", []string{}, 0, HelpText(), ""},
		{"unknown argument", []string{"--unknown"}, 2, "", "mmpzify: unknown argument: --unknown\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.wantCode {
				t.Fatalf("run(%v) = %d, want %d", tt.args, got, tt.wantCode)
			}
			if stdout.String() != tt.wantOut {
				t.Fatalf("stdout = %q, want %q", stdout.String(), tt.wantOut)
			}
			if stderr.String() != tt.wantErr {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.wantErr)
			}
		})
	}
}
