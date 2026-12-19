// Package cli dispatches the mmpzify command line.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/version"
)

const usage = `Usage: mmpzify <command> [options]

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

// Run dispatches a command line and returns the process exit code.
func Run(args []string) int {
	return run(args, os.Stdout, os.Stderr)
}

// VersionText returns the exact --version stdout line including newline.
func VersionText() string {
	return version.Full() + "\n"
}

// HelpText returns the exact --help stdout text.
func HelpText() string {
	return usage
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--version" {
		fmt.Fprint(stdout, VersionText())
		return 0
	}
	if len(args) == 0 || args[0] == "--help" {
		fmt.Fprint(stdout, HelpText())
		return 0
	}
	if args[0] == "inspect" {
		return runInspect(args[1:], stdout, stderr)
	}
	if args[0] == "plan" {
		return runPlan(args[1:], stdout, stderr)
	}
	if args[0] == "convert" {
		return runConvert(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "mmpzify: unknown argument: %s\n", args[0])
	return 2
}
