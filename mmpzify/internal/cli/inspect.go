package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/mod"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/s3m"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

type inspectResult struct {
	OK         bool   `json:"ok"`
	Format     string `json:"format"`
	Title      string `json:"title"`
	Magic      string `json:"magic"`
	Channels   int    `json:"channels"`
	SongLength int    `json:"song_length"`
	Restart    int    `json:"restart"`
	Orders     []int  `json:"orders"`
	Patterns   int    `json:"patterns"`
	Samples    int    `json:"samples"`
}

func runInspect(args []string, stdout, stderr io.Writer) int {
	var opts mod.Options
	jsonOutput := false
	path := ""

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			jsonOutput = true
		case "--strict":
			opts.Strict = true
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
			opts.AssumeChannels = value
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(stderr, "mmpzify: unknown argument: %s\n", arg)
				return 2
			}
			if path != "" {
				fmt.Fprintln(stderr, "mmpzify: inspect accepts one file")
				return 2
			}
			path = arg
		}
	}

	if path == "" {
		fmt.Fprintln(stderr, "mmpzify: inspect requires a file")
		return 2
	}

	project, diagnostics, err := parseInspectFile(path, opts)
	if err != nil {
		printDiagnostics(stderr, diagnostics)
		if len(diagnostics) == 0 {
			fmt.Fprintf(stderr, "mmpzify: %v\n", err)
			return 3
		}
		return exitCodeForDiagnostics(diagnostics)
	}

	printDiagnostics(stderr, diagnostics)

	if jsonOutput {
		if err := json.NewEncoder(stdout).Encode(newInspectResult(project)); err != nil {
			fmt.Fprintf(stderr, "mmpzify: %v\n", err)
			return 5
		}
		return 0
	}

	printInspect(stdout, path, project)
	return 0
}

func parseInspectFile(path string, opts mod.Options) (*tracker.Project, []diag.Diagnostic, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var project *tracker.Project
	var diagnostics []diag.Diagnostic
	switch {
	case mod.Has31SampleMagic(data):
		project, diagnostics, err = mod.ParseBytes(data, path, opts)
	case s3m.Detect(data):
		project, diagnostics, err = s3m.ParseBytes(data, path, s3m.Options{Strict: opts.Strict, MaxFileSize: opts.MaxFileSize})
	default:
		project, diagnostics, err = mod.ParseBytes(data, path, opts)
	}
	if err != nil {
		return nil, diagnostics, err
	}
	sum := sha256.Sum256(data)
	project.SourceSHA256 = hex.EncodeToString(sum[:])
	return project, diagnostics, nil
}

func newInspectResult(project *tracker.Project) inspectResult {
	return inspectResult{
		OK:         true,
		Format:     string(project.Format),
		Title:      project.Title,
		Magic:      project.Metadata["magic"],
		Channels:   project.Channels,
		SongLength: project.SongLength,
		Restart:    project.Restart,
		Orders:     project.Orders,
		Patterns:   len(project.Patterns),
		Samples:    len(project.Samples) - 1,
	}
}

func printInspect(w io.Writer, path string, project *tracker.Project) {
	magic := project.Metadata["magic"]
	if magic == "" {
		magic = "(none)"
	}
	fmt.Fprintf(w, "mmpzify inspect: %s\n", path)
	fmt.Fprintf(w, "format: %s\n", project.Format)
	fmt.Fprintf(w, "title: %s\n", project.Title)
	fmt.Fprintf(w, "magic: %s channels: %d\n", magic, project.Channels)
	fmt.Fprintf(w, "song_length: %d restart: %d\n", project.SongLength, project.Restart)
	fmt.Fprint(w, "orders:")
	for _, order := range project.Orders {
		fmt.Fprintf(w, " %d", order)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "patterns: %d\n", len(project.Patterns))
	fmt.Fprintf(w, "samples: %d\n", len(project.Samples)-1)
	if project.Format == tracker.FormatS3M {
		return
	}
	for i := 1; i < len(project.Samples); i++ {
		sample := project.Samples[i]
		fmt.Fprintf(w, "  S%02d name=%q length=%d volume=%d finetune=%d loop=%d+%d sha256=%s\n",
			i, sample.Name, sample.Length, sample.Volume, sample.Finetune, sample.LoopStart, sample.LoopLength, sample.SHA256)
	}
}

func printDiagnostics(w io.Writer, diagnostics []diag.Diagnostic) {
	for _, diagnostic := range diagnostics {
		fmt.Fprintf(w, "mmpzify: %s: %s\n", diagnostic.Code, diagnostic.Message)
	}
}

func exitCodeForDiagnostics(diagnostics []diag.Diagnostic) int {
	for _, diagnostic := range diagnostics {
		switch diagnostic.Code {
		case "E_INPUT_TOO_LARGE", "E_ROW_LIMIT", "E_XML_TOO_LARGE":
			return 7
		}
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == diag.Error {
			return 4
		}
	}
	return 0
}
