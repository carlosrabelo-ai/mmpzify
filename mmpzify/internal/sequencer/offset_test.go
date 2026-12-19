package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func loopSample() *tracker.Sample {
	return &tracker.Sample{
		Index: 1, Name: "loop", PCM: []byte{0, 1, 2, 3, 4, 5, 6, 7},
		BitDepth: 8, Channels: 1, LoopStart: 4, LoopLength: 4, LoopEnabled: true,
	}
}

func TestOffsetZeroNoop(t *testing.T) {
	sample := loopSample()
	defer func() {
		if len(sample.PCM) != 8 || sample.LoopStart != 4 {
			t.Fatal("source sample mutated")
		}
	}()
	if variant, diagnostics := sampleOffsetVariant(sample, 0); variant != nil || len(diagnostics) != 0 {
		t.Fatalf("zero offset = %v/%v, want no variant", variant, diagnostics)
	}
}

func TestOffsetIgnoredWithoutNote(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0x9, Param: 0x01}
	plan, diagnostics := Build(project, Options{})
	if !hasDiagnostic(diagnostics, "W_SAMPLE_OFFSET_IGNORED") {
		t.Fatalf("diagnostics = %v, want W_SAMPLE_OFFSET_IGNORED", diagnostics)
	}
	if len(plan.Channels[0].Events) != 0 || len(plan.Variants) != 0 {
		t.Fatalf("plan = events %+v variants %v, want none", plan.Channels[0].Events, plan.Variants)
	}
}

func TestOffsetVariantPCM(t *testing.T) {
	sample := loopSample()
	variant, diagnostics := sampleOffsetVariant(sample, 2)
	if variant == nil || len(diagnostics) != 0 {
		t.Fatalf("variant = %v, diagnostics = %v", variant, diagnostics)
	}
	if len(variant.PCM) != 6 || variant.PCM[0] != 2 || variant.Length != 6 {
		t.Fatalf("variant PCM = %v length %d, want trimmed", variant.PCM, variant.Length)
	}
	if len(sample.PCM) != 8 || sample.LoopStart != 4 {
		t.Fatal("source sample mutated")
	}
}

func TestOffsetVariantName(t *testing.T) {
	variant, _ := sampleOffsetVariant(loopSample(), 2)
	if variant == nil || variant.Name != "loop @2" {
		t.Fatalf("variant name = %q, want %q", variant.Name, "loop @2")
	}
	variant, _ = sampleOffsetVariant(loopSample(), 256)
	if variant != nil {
		t.Fatalf("offset beyond PCM = %v, want nil", variant)
	}
}

func TestOffsetOOB(t *testing.T) {
	sample := loopSample()
	variant, diagnostics := sampleOffsetVariant(sample, 8)
	if variant != nil || len(diagnostics) != 1 || diagnostics[0].Code != "W_SAMPLE_OFFSET_OOB" {
		t.Fatalf("variant = %v, diagnostics = %v, want W_SAMPLE_OFFSET_OOB", variant, diagnostics)
	}
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x01}
	plan, diagnostics := Build(project, Options{})
	if !hasDiagnostic(diagnostics, "W_SAMPLE_OFFSET_OOB") {
		t.Fatalf("diagnostics = %v, want W_SAMPLE_OFFSET_OOB", diagnostics)
	}
	if len(plan.Channels[0].Events) != 0 {
		t.Fatalf("events = %v, want dropped note", plan.Channels[0].Events)
	}
}

func TestOffsetLoopAdjust(t *testing.T) {
	variant, _ := sampleOffsetVariant(loopSample(), 2)
	if variant == nil || !variant.LoopEnabled || variant.LoopStart != 2 || variant.LoopLength != 4 {
		t.Fatalf("variant = %+v, want loop start 2 length 4", variant)
	}
}

func TestOffsetLoopDisabled(t *testing.T) {
	sample := loopSample()
	sample.LoopStart = 1
	variant, diagnostics := sampleOffsetVariant(sample, 2)
	if variant == nil || variant.LoopEnabled {
		t.Fatalf("variant = %+v, want disabled loop", variant)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "W_OFFSET_LOOP_DISABLED" {
		t.Fatalf("diagnostics = %v, want W_OFFSET_LOOP_DISABLED", diagnostics)
	}
}

func TestVariantLimit(t *testing.T) {
	project := eventProject()
	project.Samples[1].PCM = make([]byte, 1024)
	project.Samples[1].Length = 1024
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x01}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x02}

	plan, diagnostics := Build(project, Options{MaxSampleVariants: 1})
	if !hasDiagnostic(diagnostics, "W_SAMPLE_VARIANT_LIMIT") {
		t.Fatalf("diagnostics = %v, want W_SAMPLE_VARIANT_LIMIT", diagnostics)
	}
	if len(plan.Variants) != 1 {
		t.Fatalf("variants = %d, want 1", len(plan.Variants))
	}
	events := plan.Channels[0].Events
	if len(events) != 2 || events[0].Offset != 256 || events[1].Offset != 0 {
		t.Fatalf("events = %+v, want first offset and second ignored", events)
	}
	if len(project.Samples[1].PCM) != 1024 {
		t.Fatal("source sample mutated")
	}
}

func TestVariantOffsetRecordedInEventAndPair(t *testing.T) {
	project := eventProject()
	project.Samples[1].PCM = make([]byte, 1024)
	project.Samples[1].Length = 1024
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x01}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Variants) != 1 || plan.Variants[0].Offset != 256 || len(plan.Variants[0].Data.PCM) != 768 {
		t.Fatalf("variants = %+v, want single trimmed 256-offset variant", plan.Variants)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Offset != 256 {
		t.Fatalf("events = %+v, want Offset 256", events)
	}
	if len(plan.UsedPairs) != 1 || plan.UsedPairs[0] != (tracker.Pair{Channel: 0, Sample: 1, Offset: 256}) {
		t.Fatalf("used pairs = %+v, want offset 256", plan.UsedPairs)
	}
}
