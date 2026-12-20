package sequencer

import (
	"fmt"
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const maxSampleVariants = 64

type variantDedupKey struct {
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

type variantMapKey struct {
	Channel  int
	Sample   int
	Offset   int
	Filtered bool
	Mutation int
}

type variantBuilder struct {
	limit    int
	seen     map[variantDedupKey]bool
	variants map[variantMapKey]tracker.SampleVariant
}

func newVariantBuilder(limit int) *variantBuilder {
	if limit <= 0 {
		limit = maxSampleVariants
	}
	return &variantBuilder{
		limit:    limit,
		seen:     make(map[variantDedupKey]bool),
		variants: make(map[variantMapKey]tracker.SampleVariant),
	}
}

func (b *variantBuilder) add(channel, sample, offset int, data *tracker.Sample) (bool, bool) {
	return b.addVariant(channel, sample, offset, false, 0, data)
}

func (b *variantBuilder) addVariant(channel, sample, offset int, filtered bool, mutation int, data *tracker.Sample) (bool, bool) {
	key := variantMapKey{Channel: channel, Sample: sample, Offset: offset, Filtered: filtered, Mutation: mutation}
	variantKey := variantDedupKey{Sample: sample, Offset: offset, Filtered: filtered, Mutation: mutation}
	if _, ok := b.variants[key]; ok {
		return true, false
	}
	if !b.seen[variantKey] {
		if len(b.seen) >= b.limit {
			return false, true
		}
		b.seen[variantKey] = true
	}
	b.variants[key] = tracker.SampleVariant{
		Channel: channel, Sample: sample, Offset: offset,
		Filtered: filtered, Mutation: mutation, Data: *data,
	}
	return true, false
}

func (b *variantBuilder) build() []tracker.SampleVariant {
	out := make([]tracker.SampleVariant, 0, len(b.variants))
	for _, variant := range b.variants {
		out = append(out, variant)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Channel != out[j].Channel {
			return out[i].Channel < out[j].Channel
		}
		if out[i].Sample != out[j].Sample {
			return out[i].Sample < out[j].Sample
		}
		if out[i].Offset != out[j].Offset {
			return out[i].Offset < out[j].Offset
		}
		if out[i].Filtered != out[j].Filtered {
			return !out[i].Filtered
		}
		return out[i].Mutation < out[j].Mutation
	})
	return out
}

func sampleOffsetBytes(param int) int {
	return param * 256
}

func sampleOffsetVariant(sample *tracker.Sample, offsetBytes int) (*tracker.Sample, []diag.Diagnostic) {
	if sample == nil || offsetBytes <= 0 {
		return nil, nil
	}
	bytesPerSample := sample.BitDepth / 8
	if bytesPerSample <= 0 {
		bytesPerSample = 1
	}
	channels := sample.Channels
	if channels <= 0 {
		channels = 1
	}
	frameBytes := bytesPerSample * channels
	startByte := (offsetBytes / frameBytes) * frameBytes
	if startByte >= len(sample.PCM) {
		return nil, []diag.Diagnostic{{
			Code:     "W_SAMPLE_OFFSET_OOB",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("sample %d offset %d exceeds length %d", sample.Index, offsetBytes, len(sample.PCM)),
			Context:  diag.Context{Sample: sample.Index},
		}}
	}
	frameOffset := startByte / frameBytes
	frames := len(sample.PCM) / frameBytes
	variant := *sample
	variant.Name = fmt.Sprintf("%s @%d", sample.Name, offsetBytes)
	var diagnostics []diag.Diagnostic
	if !variant.LoopEnabled || variant.LoopLength <= 0 {
		variant.PCM = append([]byte(nil), sample.PCM[startByte:]...)
		variant.Length = len(variant.PCM)
		variant.LoopEnabled = false
		variant.LoopStart = 0
		variant.LoopLength = 0
		return &variant, nil
	}
	loopStart := sample.LoopStart
	if loopStart < 0 {
		loopStart = 0
	}
	if loopStart > frames {
		loopStart = frames
	}
	loopEnd := sample.LoopStart + sample.LoopLength
	if loopEnd > frames {
		loopEnd = frames
	}
	if loopEnd <= loopStart {
		variant.PCM = append([]byte(nil), sample.PCM[startByte:]...)
		variant.Length = len(variant.PCM)
		variant.LoopEnabled = false
		variant.LoopStart = 0
		variant.LoopLength = 0
		return &variant, nil
	}
	switch {
	case frameOffset >= loopEnd:
		variant.PCM = append([]byte(nil), sample.PCM[startByte:]...)
		variant.Length = len(variant.PCM)
		variant.LoopEnabled = false
		variant.LoopStart = 0
		variant.LoopLength = 0
		diagnostics = append(diagnostics, diag.Diagnostic{
			Code:     "W_OFFSET_LOOP_DISABLED",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("sample %d loop starts before offset %d", sample.Index, offsetBytes),
			Context:  diag.Context{Sample: sample.Index},
		})
	case frameOffset <= loopStart:
		variant.PCM = append([]byte(nil), sample.PCM[startByte:]...)
		variant.Length = len(variant.PCM)
		variant.LoopStart = loopStart - frameOffset
		variant.LoopLength = loopEnd - loopStart
		variant.LoopEnabled = true
	default:
		loopStartByte := loopStart * frameBytes
		loopEndByte := loopEnd * frameBytes
		pcm := make([]byte, 0, loopEndByte-startByte+loopEndByte-loopStartByte)
		pcm = append(pcm, sample.PCM[startByte:loopEndByte]...)
		pcm = append(pcm, sample.PCM[loopStartByte:loopEndByte]...)
		variant.PCM = pcm
		variant.Length = len(pcm)
		variant.LoopEnabled = true
		variant.LoopStart = loopEnd - frameOffset
		variant.LoopLength = loopEnd - loopStart
	}
	return &variant, diagnostics
}
