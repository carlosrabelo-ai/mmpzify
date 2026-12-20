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
	variant, diagnostics := sampleOffsetVariant(sample, 5)
	if variant == nil || variant.LoopEnabled {
		t.Fatalf("variant = %+v, want disabled loop", variant)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "W_OFFSET_LOOP_DISABLED" {
		t.Fatalf("diagnostics = %v, want W_OFFSET_LOOP_DISABLED", diagnostics)
	}
}

func TestOffsetLoopConcatPreserved(t *testing.T) {
	sample := loopSample()
	sample.LoopStart = 1
	sample.LoopLength = 4
	variant, diagnostics := sampleOffsetVariant(sample, 2)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	wantPCM := []byte{2, 3, 4, 1, 2, 3, 4}
	if variant == nil || !variant.LoopEnabled || variant.LoopStart != 3 || variant.LoopLength != 4 ||
		variant.Length != len(wantPCM) || string(variant.PCM) != string(wantPCM) {
		t.Fatalf("variant = %+v PCM=%v, want loop start 3 length 4 PCM %v", variant, variant.PCM, wantPCM)
	}
}

func TestOffsetStartAtLoopEndDisabled(t *testing.T) {
	sample := loopSample()
	sample.LoopStart = 1
	sample.LoopLength = 4
	variant, diagnostics := sampleOffsetVariant(sample, 5)
	if variant == nil || variant.LoopEnabled || variant.LoopStart != 0 || variant.LoopLength != 0 {
		t.Fatalf("variant = %+v, want disabled loop at loop end", variant)
	}
	if string(variant.PCM) != string([]byte{5, 6, 7}) || variant.Length != 3 {
		t.Fatalf("variant PCM = %v length %d, want [5 6 7]/3", variant.PCM, variant.Length)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "W_OFFSET_LOOP_DISABLED" {
		t.Fatalf("diagnostics = %v, want W_OFFSET_LOOP_DISABLED", diagnostics)
	}
}

func TestOffsetBeforeLoopStart(t *testing.T) {
	variant, diagnostics := sampleOffsetVariant(loopSample(), 2)
	if len(diagnostics) != 0 || variant == nil {
		t.Fatalf("variant=%v diagnostics=%v, want variant and no diagnostics", variant, diagnostics)
	}
	if !variant.LoopEnabled || variant.LoopStart != 2 || variant.LoopLength != 4 {
		t.Fatalf("variant = %+v, want loop start 2 length 4", variant)
	}
}

func TestOffsetLoopConcatWithFilter(t *testing.T) {
	project := eventProject()
	pcm := make([]byte, 512)
	for i := range pcm {
		pcm[i] = byte(i)
	}
	sample := tracker.Sample{
		Index: 1, Name: "loop", Length: 512, PCM: pcm,
		BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
		LoopStart: 64, LoopLength: 256, LoopEnabled: true,
	}
	project.Samples[1] = sample
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xE, Param: 0x00}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x01}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Variants) != 1 {
		t.Fatalf("variants = %+v, want one filtered offset variant", plan.Variants)
	}
	variant := plan.Variants[0]
	if !variant.Filtered || variant.Offset != 256 || variant.Channel != 0 || variant.Sample != 1 {
		t.Fatalf("variant = %+v, want filtered offset 256", variant)
	}
	offsetVariant, offsetDiagnostics := sampleOffsetVariant(&sample, 256)
	if len(offsetDiagnostics) != 0 || offsetVariant == nil {
		t.Fatalf("offset variant = %v diagnostics = %v", offsetVariant, offsetDiagnostics)
	}
	want := filterSample(*offsetVariant)
	if string(variant.Data.PCM) != string(want.PCM) || variant.Data.Length != want.Length || variant.Data.SHA256 != want.SHA256 {
		t.Fatalf("variant data mismatch with filter(offset(sample))")
	}
	if len(project.Samples[1].PCM) != 512 || string(project.Samples[1].PCM) != string(pcm) {
		t.Fatal("source sample was mutated")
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

func TestVariantDedup(t *testing.T) {
	builder := newVariantBuilder(1)
	sample := loopSample()
	if ok, limited := builder.add(0, 1, 256, sample); !ok || limited {
		t.Fatalf("first add = %v,%v, want true,false", ok, limited)
	}
	if ok, limited := builder.add(0, 1, 256, sample); !ok || limited {
		t.Fatalf("duplicate add = %v,%v, want true,false", ok, limited)
	}
	if ok, limited := builder.add(1, 1, 256, sample); !ok || limited {
		t.Fatalf("same pair other channel = %v,%v, want true,false shared pair count", ok, limited)
	}
	if ok, limited := builder.add(0, 1, 512, sample); ok || !limited {
		t.Fatalf("new pair over limit = %v,%v, want false,true", ok, limited)
	}
	variants := builder.build()
	if len(variants) != 2 {
		t.Fatalf("variants = %+v, want two channel variants sharing pair", variants)
	}
	if variants[0].Channel != 0 || variants[0].Offset != 256 || variants[1].Channel != 1 || variants[1].Offset != 256 {
		t.Fatalf("variants order = %+v, want sorted channel order at offset 256", variants)
	}
}

func TestVariantDefaultLimit(t *testing.T) {
	builder := newVariantBuilder(0)
	sample := loopSample()
	for offset := 1; offset <= 64; offset++ {
		if ok, limited := builder.add(0, 1, offset, sample); !ok || limited {
			t.Fatalf("add offset %d = %v,%v, want true,false", offset, ok, limited)
		}
	}
	if ok, limited := builder.add(0, 1, 65, sample); ok || !limited {
		t.Fatalf("65th variant = %v,%v, want false,true default limit 64", ok, limited)
	}
}

func TestVariantDedupAcrossRows(t *testing.T) {
	project := eventProject()
	project.Samples[1].PCM = make([]byte, 1024)
	project.Samples[1].Length = 1024
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x01}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x9, Param: 0x01}

	plan, diagnostics := Build(project, Options{MaxSampleVariants: 1})
	if hasDiagnostic(diagnostics, "W_SAMPLE_VARIANT_LIMIT") {
		t.Fatalf("diagnostics = %v, want no limit warning for repeated pair", diagnostics)
	}
	if len(plan.Variants) != 1 {
		t.Fatalf("variants = %d, want 1 deduplicated pair", len(plan.Variants))
	}
	events := plan.Channels[0].Events
	if len(events) != 2 || events[0].Offset != 256 || events[1].Offset != 256 {
		t.Fatalf("events = %+v, want both notes at offset 256", events)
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
