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

type variantKey struct {
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

type channelVariantKey struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

type instrumentSpec struct {
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
	Name     string
	Data     *tracker.Sample
}

type trackSpec struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
	Name     string
	Data     *tracker.Sample
}

func variantTokens(name string, offset int, filtered bool, mutation int) string {
	if offset > 0 {
		name += fmt.Sprintf(" @%d", offset)
	}
	if filtered {
		name += " LPF"
	}
	if mutation > 0 {
		name += fmt.Sprintf(" EF%03d", mutation)
	}
	return name
}

func buildInstruments(plan *tracker.Plan) ([]instrumentSpec, []diag.Diagnostic) {
	if plan == nil || plan.Project == nil {
		return nil, nil
	}
	pairs := append([]tracker.Pair(nil), plan.UsedPairs...)
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Channel != pairs[j].Channel {
			return pairs[i].Channel < pairs[j].Channel
		}
		if pairs[i].Sample != pairs[j].Sample {
			return pairs[i].Sample < pairs[j].Sample
		}
		if pairs[i].Offset != pairs[j].Offset {
			return pairs[i].Offset < pairs[j].Offset
		}
		if pairs[i].Filtered != pairs[j].Filtered {
			return !pairs[i].Filtered
		}
		return pairs[i].Mutation < pairs[j].Mutation
	})

	seen := make(map[variantKey]struct{})
	var instruments []instrumentSpec
	var diagnostics []diag.Diagnostic
	for _, pair := range pairs {
		if pair.Sample <= 0 || pair.Sample >= len(plan.Project.Samples) {
			continue
		}
		sample := &plan.Project.Samples[pair.Sample]
		if pair.Offset > 0 || pair.Filtered || pair.Mutation > 0 {
			if variant := sampleVariant(plan, pair); variant != nil {
				sample = variant
			}
		}
		key := variantKey{Sample: pair.Sample, Offset: pair.Offset, Filtered: pair.Filtered, Mutation: pair.Mutation}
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
		name = variantTokens(name, pair.Offset, pair.Filtered, pair.Mutation)
		instruments = append(instruments, instrumentSpec{
			Sample:   pair.Sample,
			Offset:   pair.Offset,
			Filtered: pair.Filtered,
			Mutation: pair.Mutation,
			Name:     sanitizeTrackName(name),
			Data:     sample,
		})
	}
	return instruments, diagnostics
}

func buildTracks(plan *tracker.Plan) ([]trackSpec, []diag.Diagnostic) {
	if plan == nil || plan.Project == nil {
		return nil, nil
	}
	instruments, diagnostics := buildInstruments(plan)
	instData := make(map[variantKey]*tracker.Sample, len(instruments))
	for i := range instruments {
		inst := &instruments[i]
		instData[variantKey{Sample: inst.Sample, Offset: inst.Offset, Filtered: inst.Filtered, Mutation: inst.Mutation}] = inst.Data
	}

	perChannel := make([][]variantKey, plan.Project.Channels)
	seen := make([]map[variantKey]struct{}, plan.Project.Channels)
	for i := range seen {
		seen[i] = make(map[variantKey]struct{})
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
			key := variantKey{Sample: event.Sample, Offset: event.Offset, Filtered: event.Filtered, Mutation: event.Mutation}
			if _, ok := instData[key]; !ok {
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
			if keys[i].Offset != keys[j].Offset {
				return keys[i].Offset < keys[j].Offset
			}
			if keys[i].Filtered != keys[j].Filtered {
				return !keys[i].Filtered
			}
			return keys[i].Mutation < keys[j].Mutation
		})
		multi := len(keys) > 1
		for _, key := range keys {
			data := instData[key]
			name := fmt.Sprintf("Channel %d", channel+1)
			if multi || key.Filtered || key.Mutation > 0 {
				name = fmt.Sprintf("Channel %d · S%02d", channel+1, key.Sample)
				name = variantTokens(name, key.Offset, key.Filtered, key.Mutation)
			}
			tracks = append(tracks, trackSpec{
				Channel:  channel,
				Sample:   key.Sample,
				Offset:   key.Offset,
				Filtered: key.Filtered,
				Mutation: key.Mutation,
				Name:     sanitizeTrackName(name),
				Data:     data,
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
	pairs := make(map[channelVariantKey]struct{}, len(tracks))
	for _, track := range tracks {
		pairs[channelVariantKey{
			Channel: track.Channel, Sample: track.Sample, Offset: track.Offset,
			Filtered: track.Filtered, Mutation: track.Mutation,
		}] = struct{}{}
	}
	instruments, _ := buildInstruments(plan)
	instKeys := make(map[variantKey]struct{}, len(instruments))
	for _, inst := range instruments {
		instKeys[variantKey{Sample: inst.Sample, Offset: inst.Offset, Filtered: inst.Filtered, Mutation: inst.Mutation}] = struct{}{}
	}

	warned := make(map[channelVariantKey]struct{})
	var diagnostics []diag.Diagnostic
	for _, channel := range plan.Channels {
		for _, event := range channel.Events {
			if event.Kind != tracker.EventNoteOn {
				continue
			}
			warnKey := channelVariantKey{
				Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
				Filtered: event.Filtered, Mutation: event.Mutation,
			}
			instKey := variantKey{Sample: event.Sample, Offset: event.Offset, Filtered: event.Filtered, Mutation: event.Mutation}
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
	if event.Offset > 0 || event.Filtered || event.Mutation > 0 {
		if variant := sampleVariant(plan, tracker.Pair{
			Channel: event.Channel, Sample: event.Sample, Offset: event.Offset,
			Filtered: event.Filtered, Mutation: event.Mutation,
		}); variant != nil {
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
		if variant.Channel == pair.Channel && variant.Sample == pair.Sample && variant.Offset == pair.Offset &&
			variant.Filtered == pair.Filtered && variant.Mutation == pair.Mutation {
			return &variant.Data
		}
	}
	for i := range plan.Variants {
		variant := &plan.Variants[i]
		if variant.Sample == pair.Sample && variant.Offset == pair.Offset &&
			variant.Filtered == pair.Filtered && variant.Mutation == pair.Mutation {
			return &variant.Data
		}
	}
	return nil
}

// ExportDiagnostics returns empty-sample track and note warnings for a plan.
func ExportDiagnostics(plan *tracker.Plan) []diag.Diagnostic {
	tracks, diagnostics := buildTracks(plan)
	noteDiagnostics, _ := validateNoteTracks(plan, tracks)
	diagnostics = append(diagnostics, noteDiagnostics...)
	return append(diagnostics, DetuneDiagnostics(plan)...)
}

// LayoutCounts returns the shared-instrument count and exported instrument-track count.
func LayoutCounts(plan *tracker.Plan) (instruments, tracks int) {
	inst, _ := buildInstruments(plan)
	tr, _ := buildTracks(plan)
	return len(inst), len(tr)
}
