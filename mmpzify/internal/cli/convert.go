package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/lmms"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/mod"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/sequencer"
)

func runConvert(args []string, stdout, stderr io.Writer) int {
	output := ""
	overwrite := false
	var inputs []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-o", "--output":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "mmpzify: missing value for %s\n", arg)
				return 2
			}
			i++
			output = args[i]
		case "--overwrite":
			overwrite = true
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(stderr, "mmpzify: unknown argument: %s\n", arg)
				return 2
			}
			inputs = append(inputs, arg)
		}
	}

	if len(inputs) == 0 {
		fmt.Fprintln(stderr, "mmpzify: convert requires an input")
		return 2
	}
	if len(inputs) > 1 {
		fmt.Fprintln(stderr, "mmpzify: convert accepts one file")
		return 2
	}

	input := inputs[0]
	if output == "" {
		output = defaultMMPOutput(input)
	}

	if !strings.EqualFold(filepath.Ext(output), ".mmp") {
		printDiagnostics(stderr, []diag.Diagnostic{{
			Code:     "E_BAD_FORMAT",
			Severity: diag.Error,
			Message:  fmt.Sprintf("output path must end with .mmp: %s", output),
		}})
		return 2
	}
	if samePath(input, output) {
		printDiagnostics(stderr, []diag.Diagnostic{{
			Code:     "E_OUTPUT_IS_INPUT",
			Severity: diag.Error,
			Message:  "output resolves to the input file",
		}})
		return 2
	}
	if !overwrite {
		if _, err := os.Stat(output); err == nil {
			printDiagnostics(stderr, []diag.Diagnostic{{
				Code:     "E_OUTPUT_EXISTS",
				Severity: diag.Error,
				Message:  fmt.Sprintf("output %s already exists", output),
			}})
			return 5
		}
	}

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
		Overwrite:   overwrite,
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

func samePath(input, output string) bool {
	inputAbs, err := filepath.Abs(input)
	if err != nil {
		return false
	}
	outputAbs, err := filepath.Abs(output)
	if err != nil {
		return false
	}
	if inputAbs == outputAbs {
		return true
	}
	inputResolved, inputErr := filepath.EvalSymlinks(inputAbs)
	outputResolved, outputErr := filepath.EvalSymlinks(outputAbs)
	return inputErr == nil && outputErr == nil && inputResolved == outputResolved
}
