// Package cli dispatches the mmpzify command line.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/version"
)

// Run dispatches a command line and returns the process exit code.
func Run(args []string) int {
	return run(args, os.Stdout, os.Stderr)
}

// VersionText returns the exact --version stdout line including newline.
func VersionText() string {
	return version.Full() + "\n"
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--version" {
		fmt.Fprint(stdout, VersionText())
		return 0
	}
	return 0
}
