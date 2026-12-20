// Package sequencer flattens a tracker project into a timed plan.
package sequencer

import (
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

// Options controls sequence planning.
type Options struct {
	MaxRows           int
	DXXWrap           bool
	MaxSampleVariants int
}

type channelState struct {
	index           int
	sample          int
	period          int
	volume          int
	pan             int
	noteActive      bool
	noteStart       int
	noteKey         int
	noteDetune      float64
	effectMemory    map[string]int
	targetPeriod    int
	vibratoPos      int
	vibratoSpeed    int
	vibratoDepth    int
	tremoloPos      int
	tremoloSpeed    int
	tremoloDepth    int
	detuneOffset    float64
	loopStartRow    int
	loopCount       int
	glissando       bool
	slidePeriod     int
	vibratoWaveform int
	tremoloWaveform int
	filterEnabled   bool
	efxSpeed        int
	efxAccumulator  int
	efxCursor       int
	tremorCount     int
	lastTremorParam int
	lastTremorRow   bool
}

func newChannelState(index int, initialPan ...int) channelState {
	pan := 0
	if len(initialPan) > 0 {
		pan = clampPan(initialPan[0])
	}
	return channelState{
		index:        index,
		volume:       64,
		pan:          pan,
		effectMemory: make(map[string]int),
	}
}

func initialChannelPan(project *tracker.Project, channel int) int {
	if project == nil || channel < 0 || channel >= len(project.ChannelPan) {
		return 0
	}
	return clampPan(project.ChannelPan[channel])
}

func clampPan(pan int) int {
	if pan < -100 {
		return -100
	}
	if pan > 100 {
		return 100
	}
	return pan
}

// Build flattens a tracker project into a format-independent plan.
func Build(project *tracker.Project, opts Options) (*tracker.Plan, []diag.Diagnostic) {
	if project == nil {
		return &tracker.Plan{}, nil
	}
	if project.Channels <= 0 {
		return &tracker.Plan{Project: project}, nil
	}

	played, diagnostics := simulateOrder(project, opts)
	if hasError(diagnostics) {
		return &tracker.Plan{Project: project}, diagnostics
	}

	tempo, tempoDiagnostics := buildTempo(project, played, opts)
	diagnostics = append(diagnostics, tempoDiagnostics...)

	total := totalTicks(played)
	channels, eventDiagnostics, pairs, automation, variants := buildEvents(project, played, total, opts)
	diagnostics = append(diagnostics, eventDiagnostics...)

	return &tracker.Plan{
		Project:    project,
		Channels:   channels,
		Tempo:      tempo,
		Automation: automation,
		Variants:   variants,
		TotalTicks: total,
		UsedPairs:  pairs,
	}, diagnostics
}

func hasError(diagnostics []diag.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == diag.Error {
			return true
		}
	}
	return false
}
