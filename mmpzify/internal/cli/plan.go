package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/mod"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/sequencer"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

type planJSON struct {
	Format   string        `json:"format"`
	Rows     int           `json:"rows"`
	Ticks    int           `json:"ticks"`
	Bars     int           `json:"bars"`
	Tempo    []planTempo   `json:"tempo"`
	Channels []planChannel `json:"channels"`
}

type planTempo struct {
	Tick    int     `json:"tick"`
	BPM     int     `json:"bpm"`
	Speed   int     `json:"speed"`
	BPMLmms float64 `json:"bpm_lmms"`
}

type planChannel struct {
	Index  int         `json:"index"`
	Events int         `json:"events"`
	Notes  int         `json:"notes"`
	Items  []planEvent `json:"items"`
}

type planEvent struct {
	Kind     string  `json:"kind"`
	Tick     int     `json:"tick"`
	Sample   int     `json:"sample,omitempty"`
	Period   int     `json:"period,omitempty"`
	Duration int     `json:"duration,omitempty"`
	Value    float64 `json:"value,omitempty"`
	Pan      int     `json:"pan,omitempty"`
}

func runPlan(args []string, stdout, stderr io.Writer) int {
	var parseOptions mod.Options
	var seqOptions sequencer.Options
	jsonOutput := false
	path := ""

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			jsonOutput = true
		case "--strict":
			parseOptions.Strict = true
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
			if path != "" {
				fmt.Fprintln(stderr, "mmpzify: plan accepts one file")
				return 2
			}
			path = arg
		}
	}

	if path == "" {
		fmt.Fprintln(stderr, "mmpzify: plan requires a file")
		return 2
	}

	project, diagnostics, err := parseModuleFile(path, parseOptions)
	if err != nil {
		printDiagnostics(stderr, diagnostics)
		if len(diagnostics) == 0 {
			fmt.Fprintf(stderr, "mmpzify: %v\n", err)
			return 3
		}
		return exitCodeForDiagnostics(diagnostics)
	}

	plan, buildDiagnostics := sequencer.Build(project, seqOptions)
	diagnostics = append(diagnostics, buildDiagnostics...)
	if parseOptions.Strict {
		promoteStrictWarnings(diagnostics)
	}
	printDiagnostics(stderr, diagnostics)
	if code := exitCodeForDiagnostics(diagnostics); code != 0 {
		return code
	}

	if jsonOutput {
		if err := json.NewEncoder(stdout).Encode(newPlanJSON(project, plan)); err != nil {
			fmt.Fprintf(stderr, "mmpzify: %v\n", err)
			return 5
		}
		return 0
	}

	printPlan(stdout, path, project, plan)
	return 0
}

func promoteStrictWarnings(diagnostics []diag.Diagnostic) {
	for i := range diagnostics {
		if diagnostics[i].Severity == diag.Warning {
			diagnostics[i].Severity = diag.Error
		}
	}
}

func newPlanJSON(project *tracker.Project, plan *tracker.Plan) planJSON {
	result := planJSON{
		Format:   string(project.Format),
		Rows:     plan.TotalTicks / 12,
		Ticks:    plan.TotalTicks,
		Bars:     plan.TotalTicks / 192,
		Tempo:    make([]planTempo, 0, len(plan.Tempo)),
		Channels: make([]planChannel, 0, len(plan.Channels)),
	}
	for _, point := range plan.Tempo {
		result.Tempo = append(result.Tempo, planTempo{
			Tick:    point.Tick,
			BPM:     point.BPM,
			Speed:   point.Speed,
			BPMLmms: point.BPMLmms,
		})
	}
	for _, channel := range plan.Channels {
		notes := 0
		items := make([]planEvent, 0, len(channel.Events))
		for _, event := range channel.Events {
			item := planEvent{Kind: eventKindName(event.Kind), Tick: event.Tick}
			switch event.Kind {
			case tracker.EventNoteOn:
				notes++
				item.Sample = event.Sample
				item.Period = event.Period
				item.Duration = event.Duration
				item.Pan = event.Pan
			case tracker.EventSetVolume:
				item.Value = event.Volume
			case tracker.EventSetPan:
				item.Pan = event.Pan
			}
			items = append(items, item)
		}
		result.Channels = append(result.Channels, planChannel{
			Index:  channel.Index + 1,
			Events: len(channel.Events),
			Notes:  notes,
			Items:  items,
		})
	}
	return result
}

func printPlan(w io.Writer, path string, project *tracker.Project, plan *tracker.Plan) {
	fmt.Fprintf(w, "mmpzify plan: %s\n", path)
	fmt.Fprintf(w, "format: %s\n", project.Format)
	fmt.Fprintf(w, "rows: %d ticks: %d bars: %d\n", plan.TotalTicks/12, plan.TotalTicks, plan.TotalTicks/192)
	fmt.Fprintln(w, "tempo:")
	for _, point := range plan.Tempo {
		fmt.Fprintf(w, "  tick %d bpm %d speed %d bpm_lmms %.1f\n", point.Tick, point.BPM, point.Speed, point.BPMLmms)
	}
	fmt.Fprintln(w, "channels:")
	for _, channel := range plan.Channels {
		notes := 0
		for _, event := range channel.Events {
			if event.Kind == tracker.EventNoteOn {
				notes++
			}
		}
		fmt.Fprintf(w, "  CH%d events %d notes %d\n", channel.Index+1, len(channel.Events), notes)
		for _, event := range channel.Events {
			switch event.Kind {
			case tracker.EventNoteOn:
				fmt.Fprintf(w, "    tick %d NOTE_ON sample=%d period=%d duration=%d\n",
					event.Tick, event.Sample, event.Period, event.Duration)
			case tracker.EventSetVolume:
				fmt.Fprintf(w, "    tick %d SET_VOLUME value=%s\n", event.Tick, formatValue(event.Volume))
			case tracker.EventSetPan:
				fmt.Fprintf(w, "    tick %d SET_PAN value=%d\n", event.Tick, event.Pan)
			}
		}
	}
}

func formatValue(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func eventKindName(kind tracker.EventKind) string {
	switch kind {
	case tracker.EventNoteOn:
		return "NOTE_ON"
	case tracker.EventSetVolume:
		return "SET_VOLUME"
	case tracker.EventSetPan:
		return "SET_PAN"
	default:
		return "UNKNOWN"
	}
}
