package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/lmms"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/mod"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/sequencer"
)

func runConvert(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "mmpzify: convert requires an input")
		return 2
	}
	if len(args) > 1 {
		fmt.Fprintln(stderr, "mmpzify: convert accepts one file")
		return 2
	}

	input := args[0]
	output := defaultMMPOutput(input)

	project, diagnostics, err := mod.ParseFile(input, mod.Options{})
	if err != nil {
		printDiagnostics(stderr, diagnostics)
		if len(diagnostics) == 0 {
			fmt.Fprintf(stderr, "mmpzify: %v\n", err)
			return 3
		}
		return exitCodeForDiagnostics(diagnostics)
	}

	plan, buildDiagnostics := sequencer.Build(project, sequencer.Options{})
	diagnostics = append(diagnostics, buildDiagnostics...)
	printDiagnostics(stderr, diagnostics)
	if code := exitCodeForDiagnostics(diagnostics); code != 0 {
		return code
	}

	exportOptions := lmms.ExportOptions{
		OutputPath:  output,
		Interp:      1,
		MaxXMLBytes: 512 << 20,
	}
	if err := lmms.Export(plan, exportOptions); err != nil {
		fmt.Fprintf(stderr, "mmpzify: %v\n", err)
		return 5
	}

	info, err := os.Stat(output)
	if err != nil {
		fmt.Fprintf(stderr, "mmpzify: %v\n", err)
		return 5
	}
	fmt.Fprintf(stdout, "convert: wrote %s (%d bytes, schema 1.2)\n", output, info.Size())
	fmt.Fprintf(stdout, "instrument tracks: %d\n", len(plan.Channels))
	return 0
}

func defaultMMPOutput(input string) string {
	stem := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	return filepath.Join(filepath.Dir(input), stem+".mmp")
}
