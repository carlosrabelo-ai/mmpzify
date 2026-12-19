package sequencer

import (
	"fmt"
	"sort"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

const maxSampleVariants = 64

type variantBuilder struct {
	limit    int
	seen     map[[2]int]bool
	variants map[[3]int]tracker.SampleVariant
}

func newVariantBuilder(limit int) *variantBuilder {
	if limit <= 0 {
		limit = maxSampleVariants
	}
	return &variantBuilder{
		limit:    limit,
		seen:     make(map[[2]int]bool),
		variants: make(map[[3]int]tracker.SampleVariant),
	}
}

func (b *variantBuilder) add(channel, sample, offset int, data *tracker.Sample) (bool, bool) {
	key := [3]int{channel, sample, offset}
	variantKey := [2]int{sample, offset}
	if _, ok := b.variants[key]; ok {
		return true, false
	}
	if !b.seen[variantKey] {
		if len(b.seen) >= b.limit {
			return false, true
		}
		b.seen[variantKey] = true
	}
	b.variants[key] = tracker.SampleVariant{Channel: channel, Sample: sample, Offset: offset, Data: *data}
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
		return out[i].Offset < out[j].Offset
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
	if offsetBytes >= len(sample.PCM) {
		return nil, []diag.Diagnostic{{
			Code:     "W_SAMPLE_OFFSET_OOB",
			Severity: diag.Warning,
			Message:  fmt.Sprintf("sample %d offset %d exceeds length %d", sample.Index, offsetBytes, len(sample.PCM)),
			Context:  diag.Context{Sample: sample.Index},
		}}
	}

	variant := *sample
	variant.PCM = append([]byte(nil), sample.PCM[offsetBytes:]...)
	variant.Length = len(variant.PCM)
	variant.Name = fmt.Sprintf("%s @%d", sample.Name, offsetBytes)
	var diagnostics []diag.Diagnostic
	if variant.LoopEnabled {
		if variant.LoopStart < offsetBytes {
			variant.LoopEnabled = false
			variant.LoopStart = 0
			variant.LoopLength = 0
			diagnostics = append(diagnostics, diag.Diagnostic{
				Code:     "W_OFFSET_LOOP_DISABLED",
				Severity: diag.Warning,
				Message:  fmt.Sprintf("sample %d loop starts before offset %d", sample.Index, offsetBytes),
				Context:  diag.Context{Sample: sample.Index},
			})
		} else {
			variant.LoopStart -= offsetBytes
		}
	}
	return &variant, diagnostics
}
