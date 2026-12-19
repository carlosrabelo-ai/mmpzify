package lmms

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

// ErrTrackMissing indicates a note has no matching channel track or instrument.
var ErrTrackMissing = errors.New("E_INTERNAL_TRACK_MISSING")

type instrumentSpec struct {
	Sample int
	Offset int
	Name   string
	Data   *tracker.Sample
}

type trackSpec struct {
	Channel int
	Sample  int
	Offset  int
	Name    string
	Data    *tracker.Sample
}

func buildInstruments(plan *tracker.Plan) ([]instrumentSpec, []diag.Diagnostic) {
	if plan == nil || plan.Project == nil {
		return nil, nil
	}
	pairs := append([]tracker.Pair(nil), plan.UsedPairs...)
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Sample != pairs[j].Sample {
			return pairs[i].Sample < pairs[j].Sample
		}
		if pairs[i].Offset != pairs[j].Offset {
			return pairs[i].Offset < pairs[j].Offset
		}
		return pairs[i].Channel < pairs[j].Channel
	})

	seen := make(map[[2]int]struct{})
	var instruments []instrumentSpec
	var diagnostics []diag.Diagnostic
	for _, pair := range pairs {
		if pair.Sample <= 0 || pair.Sample >= len(plan.Project.Samples) {
			continue
		}
		sample := &plan.Project.Samples[pair.Sample]
		if pair.Offset > 0 {
			if variant := sampleVariant(plan, pair); variant != nil {
				sample = variant
			}
		}
		key := [2]int{pair.Sample, pair.Offset}
		if _, ok := seen[key]; ok {
			continue
		}
		if sample.Length == 0 {
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_EMPTY_SAMPLE",
				Severity: diag.Warning,
				Message:  fmt.Sprintf("sample %d is empty", pair.Sample),
				Context:  diag.Context{Channel: pair.Channel, Sample: pair.Sample, Param: pair.Offset},
			})
			seen[key] = struct{}{}
			continue
		}
		seen[key] = struct{}{}
		name := fmt.Sprintf("S%02d", pair.Sample)
		if pair.Offset > 0 {
			name += fmt.Sprintf(" @%d", pair.Offset)
		}
		instruments = append(instruments, instrumentSpec{
			Sample: pair.Sample,
			Offset: pair.Offset,
			Name:   sanitizeTrackName(name),
			Data:   sample,
		})
	}
	return instruments, diagnostics
}

func buildTracks(plan *tracker.Plan) ([]trackSpec, []diag.Diagnostic) {
	if plan == nil || plan.Project == nil {
		return nil, nil
	}
	instruments, diagnostics := buildInstruments(plan)
	instData := make(map[[2]int]*tracker.Sample, len(instruments))
	for i := range instruments {
		inst := &instruments[i]
		instData[[2]int{inst.Sample, inst.Offset}] = inst.Data
	}

	type instKey struct{ Sample, Offset int }
	perChannel := make([][]instKey, plan.Project.Channels)
	seen := make([]map[instKey]struct{}, plan.Project.Channels)
	for i := range seen {
		seen[i] = make(map[instKey]struct{})
	}

	for _, channel := range plan.Channels {
		if channel.Index < 0 || channel.Index >= plan.Project.Channels {
			continue
		}
		for _, event := range channel.Events {
			if event.Kind != tracker.EventNoteOn {
				continue
			}
			if emptySampleNote(plan, event) {
				continue
			}
			key := instKey{Sample: event.Sample, Offset: event.Offset}
			if _, ok := instData[[2]int{key.Sample, key.Offset}]; !ok {
				continue
			}
			if _, ok := seen[channel.Index][key]; ok {
				continue
			}
			seen[channel.Index][key] = struct{}{}
			perChannel[channel.Index] = append(perChannel[channel.Index], key)
		}
	}

	var tracks []trackSpec
	for channel := 0; channel < plan.Project.Channels; channel++ {
		keys := perChannel[channel]
		if len(keys) == 0 {
			continue
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].Sample != keys[j].Sample {
				return keys[i].Sample < keys[j].Sample
			}
			return keys[i].Offset < keys[j].Offset
		})
		multi := len(keys) > 1
		for _, key := range keys {
			data := instData[[2]int{key.Sample, key.Offset}]
			name := fmt.Sprintf("Channel %d", channel+1)
			if multi {
				name = fmt.Sprintf("Channel %d · S%02d", channel+1, key.Sample)
				if key.Offset > 0 {
					name += fmt.Sprintf(" @%d", key.Offset)
				}
			}
			tracks = append(tracks, trackSpec{
				Channel: channel,
				Sample:  key.Sample,
				Offset:  key.Offset,
				Name:    sanitizeTrackName(name),
				Data:    data,
			})
		}
	}
	return tracks, diagnostics
}

func sanitizeTrackName(name string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7F {
			return ' '
		}
		return r
	}, name)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	runes := []rune(cleaned)
	if len(runes) > 64 {
		cleaned = string(runes[:64])
	}
	return cleaned
}

func validateNoteTracks(plan *tracker.Plan, tracks []trackSpec) ([]diag.Diagnostic, error) {
	if plan == nil || plan.Project == nil {
		return nil, nil
	}
	pairs := make(map[[3]int]struct{}, len(tracks))
	for _, track := range tracks {
		pairs[[3]int{track.Channel, track.Sample, track.Offset}] = struct{}{}
	}
	instruments, _ := buildInstruments(plan)
	instKeys := make(map[[2]int]struct{}, len(instruments))
	for _, inst := range instruments {
		instKeys[[2]int{inst.Sample, inst.Offset}] = struct{}{}
	}

	warned := make(map[[3]int]struct{})
	var diagnostics []diag.Diagnostic
	for _, channel := range plan.Channels {
		for _, event := range channel.Events {
			if event.Kind != tracker.EventNoteOn {
				continue
			}
			warnKey := [3]int{event.Channel, event.Sample, event.Offset}
			instKey := [2]int{event.Sample, event.Offset}
			if emptySampleNote(plan, event) {
				if _, ok := warned[warnKey]; !ok {
					warned[warnKey] = struct{}{}
					diagnostics = append(diagnostics, diag.Diagnostic{
						Code:     "W_NOTE_EMPTY_SAMPLE",
						Severity: diag.Warning,
						Message:  fmt.Sprintf("skipping note on empty sample %d offset %d", event.Sample, event.Offset),
						Context:  diag.Context{Channel: event.Channel, Sample: event.Sample, Param: event.Offset},
					})
				}
				continue
			}
			if _, ok := pairs[warnKey]; !ok {
				return diagnostics, fmt.Errorf("%w: channel %d sample %d offset %d", ErrTrackMissing, event.Channel, event.Sample, event.Offset)
			}
			if _, ok := instKeys[instKey]; !ok {
				return diagnostics, fmt.Errorf("%w: channel %d sample %d offset %d", ErrTrackMissing, event.Channel, event.Sample, event.Offset)
			}
		}
	}
	return diagnostics, nil
}

func emptySampleNote(plan *tracker.Plan, event tracker.Event) bool {
	if plan == nil || plan.Project == nil {
		return true
	}
	if event.Sample <= 0 || event.Sample >= len(plan.Project.Samples) {
		return true
	}
	sample := &plan.Project.Samples[event.Sample]
	if event.Offset > 0 {
		if variant := sampleVariant(plan, tracker.Pair{Channel: event.Channel, Sample: event.Sample, Offset: event.Offset}); variant != nil {
			sample = variant
		}
	}
	return sample.Length == 0
}

func sampleVariant(plan *tracker.Plan, pair tracker.Pair) *tracker.Sample {
	if plan == nil {
		return nil
	}
	for i := range plan.Variants {
		variant := &plan.Variants[i]
		if variant.Channel == pair.Channel && variant.Sample == pair.Sample && variant.Offset == pair.Offset {
			return &variant.Data
		}
	}
	for i := range plan.Variants {
		variant := &plan.Variants[i]
		if variant.Sample == pair.Sample && variant.Offset == pair.Offset {
			return &variant.Data
		}
	}
	return nil
}

// ExportDiagnostics returns empty-sample track and note warnings for a plan.
func ExportDiagnostics(plan *tracker.Plan) []diag.Diagnostic {
	_, diagnostics := buildInstruments(plan)
	_, trackDiagnostics := buildTracks(plan)
	diagnostics = append(diagnostics, trackDiagnostics...)
	tracks, _ := buildTracks(plan)
	noteDiagnostics, _ := validateNoteTracks(plan, tracks)
	return append(diagnostics, noteDiagnostics...)
}

// LayoutCounts returns the shared-instrument count and exported instrument-track count.
func LayoutCounts(plan *tracker.Plan) (instruments, tracks int) {
	inst, _ := buildInstruments(plan)
	tr, _ := buildTracks(plan)
	return len(inst), len(tr)
}
