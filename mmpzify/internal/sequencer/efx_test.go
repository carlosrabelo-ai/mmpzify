package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func efxProject(channels int) *tracker.Project {
	project := orderProject([]int{0}, 1, channels)
	project.Samples = make([]tracker.Sample, 32)
	project.Samples[1] = tracker.Sample{
		Index: 1, Name: "loop", Length: 8, PCM: []byte{0, 1, 2, 3, 4, 5, 6, 7},
		BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
		LoopStart: 0, LoopLength: 8, LoopEnabled: true,
	}
	return project
}

func TestFunkAccumulatorTable(t *testing.T) {
	want := [16]int{0, 5, 6, 7, 8, 10, 11, 13, 16, 19, 22, 26, 32, 43, 64, 128}
	if funkTable != want {
		t.Fatalf("funkTable = %v, want %v", funkTable, want)
	}
	accumulator, step := efxAccumulate(0, 15)
	if !step || accumulator != 0 {
		t.Fatalf("speed 15 accumulate = %d,%v, want 0,true", accumulator, step)
	}
	accumulator = 0
	for i := 0; i < 7; i++ {
		var stepped bool
		accumulator, stepped = efxAccumulate(accumulator, 8)
		if stepped {
			t.Fatalf("speed 8 stepped early at call %d", i+1)
		}
	}
	if accumulator, step = efxAccumulate(accumulator, 8); !step || accumulator != 0 {
		t.Fatalf("speed 8 8th call = %d,%v, want 0,true", accumulator, step)
	}
}

func TestInvertLoopCursorAndComplement(t *testing.T) {
	project := efxProject(1)
	project.Samples[1].LoopStart = 1
	project.Samples[1].LoopLength = 4
	project.Patterns[0].Cells[0] = tracker.Cell{Instrument: 1, Effect: 0xE, Param: 0xFF}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xF0}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Variants) != 1 || plan.Variants[0].Mutation != 6 {
		t.Fatalf("variants = %+v, want generation 6 snapshot", plan.Variants)
	}
	wantPCM := []byte{0, 254, 2, 3, 251, 5, 6, 7}
	if string(plan.Variants[0].Data.PCM) != string(wantPCM) {
		t.Fatalf("snapshot PCM = %v, want %v", plan.Variants[0].Data.PCM, wantPCM)
	}
}

func TestEFxNoLoopWarning(t *testing.T) {
	project := efxProject(1)
	project.Samples[1].LoopEnabled = false
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xE, Param: 0xFF}
	_, diagnostics := Build(project, Options{})
	count := 0
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_EFX_NO_LOOP" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("W_EFX_NO_LOOP count = %d, want 1; diagnostics = %v", count, diagnostics)
	}

	twoChannels := efxProject(2)
	twoChannels.Samples[1].LoopEnabled = false
	twoChannels.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xE, Param: 0xFF}
	twoChannels.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xFF}
	_, diagnostics = Build(twoChannels, Options{})
	count = 0
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_EFX_NO_LOOP" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("two-channel W_EFX_NO_LOOP count = %d, want 2; diagnostics = %v", count, diagnostics)
	}
}

func TestEFxSharedSampleMutation(t *testing.T) {
	project := efxProject(2)
	project.Patterns[0].Cells[0] = tracker.Cell{Instrument: 1, Effect: 0xE, Param: 0xFF}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0xE, Param: 0xF0}
	project.Patterns[0].Cells[5] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[1].Events
	if len(events) != 1 || events[0].Mutation != 6 {
		t.Fatalf("channel 1 events = %+v, want one note sharing generation 6", events)
	}
	if len(plan.Variants) != 1 || plan.Variants[0].Channel != 1 ||
		string(plan.Variants[0].Data.PCM) != string([]byte{0, 254, 253, 252, 251, 250, 249, 7}) {
		t.Fatalf("variants = %+v, want channel 1 snapshot from shared mutation", plan.Variants)
	}
}

func TestEFxSnapshotAtNote(t *testing.T) {
	project := efxProject(1)
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xFF}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0xE, Param: 0xF0}
	project.Patterns[0].Cells[3] = tracker.Cell{Note: 428}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 || events[0].Mutation != 0 || events[1].Mutation != 6 {
		t.Fatalf("events = %+v, want mutations 0 then 6", events)
	}
	if len(plan.Variants) != 1 || plan.Variants[0].Mutation != 6 ||
		string(plan.Variants[0].Data.PCM) != string([]byte{0, 254, 253, 252, 251, 250, 249, 7}) {
		t.Fatalf("variants = %+v, want generation 6 snapshot", plan.Variants)
	}
}

func TestEFxDisabledKeepsMutation(t *testing.T) {
	project := efxProject(1)
	project.Patterns[0].Cells[0] = tracker.Cell{Instrument: 1, Effect: 0xE, Param: 0xFF}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xF0}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[3] = tracker.Cell{Effect: 0xE, Param: 0xF0}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 || events[0].Mutation != 6 || events[1].Mutation != 6 {
		t.Fatalf("events = %+v, want both notes using generation 6", events)
	}
	if len(plan.Variants) != 1 || plan.Variants[0].Mutation != 6 {
		t.Fatalf("variants = %+v, want one reused generation 6 variant", plan.Variants)
	}
}

func TestEFxVariantLimitFallback(t *testing.T) {
	project := efxProject(1)
	project.Patterns[0].Cells[0] = tracker.Cell{Instrument: 1, Effect: 0xE, Param: 0xFF}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xF0}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[3] = tracker.Cell{Effect: 0xE, Param: 0xFF}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428}
	project.Patterns[0].Cells[5] = tracker.Cell{Note: 428}
	plan, diagnostics := Build(project, Options{MaxSampleVariants: 1})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 3 {
		t.Fatalf("events = %+v, want three notes", events)
	}
	for i, event := range events {
		if event.Mutation != 6 {
			t.Fatalf("event[%d] mutation = %d, want frozen latest snapshot 6", i, event.Mutation)
		}
	}
	if len(plan.Variants) != 1 || plan.Variants[0].Mutation != 6 {
		t.Fatalf("variants = %+v, want single generation 6 variant", plan.Variants)
	}
	if !hasDiagnostic(diagnostics, "W_SAMPLE_VARIANT_LIMIT") {
		t.Fatalf("diagnostics = %v, want W_SAMPLE_VARIANT_LIMIT", diagnostics)
	}
}
