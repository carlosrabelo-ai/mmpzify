package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/lmms"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/mod"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/sequencer"
)

type convertResult struct {
	OK       bool     `json:"ok"`
	Output   string   `json:"output"`
	Schema   string   `json:"schema"`
	Bytes    int      `json:"bytes"`
	Warnings []string `json:"warnings"`
}

func runConvert(args []string, stdout, stderr io.Writer) int {
	output := ""
	overwrite := false
	interp := 1
	sampleDir := ""
	wavRate := 0
	jsonOutput := false
	strict := false
	var parseOptions mod.Options
	var seqOptions sequencer.Options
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
		case "--sample-dir":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "mmpzify: missing value for --sample-dir")
				return 2
			}
			i++
			sampleDir = args[i]
		case "--wav-rate":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "mmpzify: missing value for --wav-rate")
				return 2
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil || value < 0 {
				fmt.Fprintf(stderr, "mmpzify: invalid value for --wav-rate: %s\n", args[i])
				return 2
			}
			wavRate = value
		case "--json":
			jsonOutput = true
		case "--strict":
			strict = true
			parseOptions.Strict = true
		case "--interp":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "mmpzify: missing value for --interp")
				return 2
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil || value < 0 || value > 2 {
				fmt.Fprintf(stderr, "mmpzify: invalid value for --interp: %s\n", args[i])
				return 2
			}
			interp = value
		case "--assume-channels":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "mmpzify: missing value for --assume-channels")
				return 2
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil {
				fmt.Fprintf(stderr, "mmpzify: invalid value for --assume-channels: %s\n", args[i])
				return 2
			}
			parseOptions.AssumeChannels = value
		case "--dxx-wrap":
			seqOptions.DXXWrap = true
		case "--max-rows":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "mmpzify: missing value for --max-rows")
				return 2
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil || value <= 0 {
				fmt.Fprintf(stderr, "mmpzify: invalid value for --max-rows: %s\n", args[i])
				return 2
			}
			seqOptions.MaxRows = value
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
	if output != "" && len(inputs) > 1 {
		fmt.Fprintln(stderr, "mmpzify: --output requires a single input")
		return 2
	}
	for _, input := range inputs {
		if info, err := os.Stat(input); err == nil && info.IsDir() {
			fmt.Fprintln(stderr, "mmpzify: directory inputs are not supported")
			return 2
		}
	}

	exitCode := 0
	multi := len(inputs) > 1
	for _, input := range inputs {
		code := convertOne(
			input, output, sampleDir, wavRate, interp, overwrite, jsonOutput, strict,
			parseOptions, seqOptions, multi, stdout, stderr,
		)
		if code != 0 && exitCode == 0 {
			exitCode = code
		}
	}
	return exitCode
}

func convertOne(input, requestedOutput, requestedSampleDir string, wavRate, interp int, overwrite, jsonOutput, strict bool, parseOptions mod.Options, seqOptions sequencer.Options, multi bool, stdout, stderr io.Writer) int {
	output := requestedOutput
	if output == "" {
		output = defaultMMPOutput(input)
	}

	if !strings.EqualFold(filepath.Ext(output), ".mmp") {
		printInputDiagnostics(stderr, input, multi, []diag.Diagnostic{{
			Code:     "E_BAD_FORMAT",
			Severity: diag.Error,
			Message:  fmt.Sprintf("output path must end with .mmp: %s", output),
		}})
		return 2
	}
	if samePath(input, output) {
		printInputDiagnostics(stderr, input, multi, []diag.Diagnostic{{
			Code:     "E_OUTPUT_IS_INPUT",
			Severity: diag.Error,
			Message:  "output resolves to the input file",
		}})
		return 2
	}
	if !overwrite {
		if _, err := os.Stat(output); err == nil {
			printInputDiagnostics(stderr, input, multi, []diag.Diagnostic{{
				Code:     "E_OUTPUT_EXISTS",
				Severity: diag.Error,
				Message:  fmt.Sprintf("output %s already exists", output),
			}})
			return 5
		}
	}

	project, diagnostics, err := parseModuleFile(input, parseOptions)
	if err != nil {
		printInputDiagnostics(stderr, input, multi, diagnostics)
		if len(diagnostics) == 0 {
			printInputError(stderr, input, multi, err)
			return 3
		}
		return exitCodeForDiagnostics(diagnostics)
	}

	plan, buildDiagnostics := sequencer.Build(project, seqOptions)
	diagnostics = append(diagnostics, buildDiagnostics...)
	diagnostics = append(diagnostics, lmms.ExportDiagnostics(plan)...)
	if strict {
		promoteStrictWarnings(diagnostics)
	}
	printInputDiagnostics(stderr, input, multi, diagnostics)
	if code := exitCodeForDiagnostics(diagnostics); code != 0 {
		return code
	}

	sampleDir := requestedSampleDir
	if sampleDir == "" {
		if requestedOutput == "" {
			sampleDir = filepath.Dir(output)
		} else {
			sampleDir = strings.TrimSuffix(output, filepath.Ext(output)) + ".samples"
		}
	}
	sourceName := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	exportOptions := lmms.ExportOptions{
		OutputPath:  output,
		SampleDir:   sampleDir,
		SourceName:  sourceName,
		WAVRate:     wavRate,
		Interp:      interp,
		MaxXMLBytes: 512 << 20,
		Overwrite:   overwrite,
	}
	if err := lmms.Export(plan, exportOptions); err != nil {
		printInputError(stderr, input, multi, err)
		return 5
	}

	info, err := os.Stat(output)
	if err != nil {
		printInputError(stderr, input, multi, err)
		return 5
	}
	if jsonOutput {
		warnings := make([]string, 0, len(diagnostics))
		for _, diagnostic := range diagnostics {
			warnings = append(warnings, diagnostic.Code)
		}
		result := convertResult{
			OK:       true,
			Output:   output,
			Schema:   "1.2",
			Bytes:    int(info.Size()),
			Warnings: warnings,
		}
		if err := json.NewEncoder(stdout).Encode(result); err != nil {
			printInputError(stderr, input, multi, err)
			return 5
		}
		return 0
	}
	fmt.Fprintf(stdout, "convert: wrote %s (%d bytes, schema 1.2)\n", output, info.Size())
	instruments, tracks := lmms.LayoutCounts(plan)
	fmt.Fprintf(stdout, "instruments: %d external -> %s\n", instruments, sampleDir)
	fmt.Fprintf(stdout, "instrument tracks: %d\n", tracks)
	variantLimit := seqOptions.MaxSampleVariants
	if variantLimit <= 0 {
		variantLimit = 64
	}
	fmt.Fprintf(stdout, "sample variants: %d (limit %d)\n", len(plan.Variants), variantLimit)
	return 0
}

func defaultMMPOutput(input string) string {
	stem := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	return filepath.Join(filepath.Dir(input), stem, stem+".mmp")
}

func printInputDiagnostics(w io.Writer, input string, multi bool, diagnostics []diag.Diagnostic) {
	if !multi {
		printDiagnostics(w, diagnostics)
		return
	}
	for _, diagnostic := range diagnostics {
		fmt.Fprintf(w, "mmpzify: %s: %s: %s\n", input, diagnostic.Code, diagnostic.Message)
	}
}

func printInputError(w io.Writer, input string, multi bool, err error) {
	if multi {
		fmt.Fprintf(w, "mmpzify: %s: %v\n", input, err)
		return
	}
	fmt.Fprintf(w, "mmpzify: %v\n", err)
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
