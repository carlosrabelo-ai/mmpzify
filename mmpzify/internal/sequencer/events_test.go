package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestTotalTicksRoundsToBar(t *testing.T) {
	tests := []struct {
		name   string
		played []playedRow
		want   int
	}{
		{name: "empty", played: nil, want: 0},
		{name: "one row", played: []playedRow{{Tick: 0, Ticks: 12}}, want: 192},
		{name: "exact bar", played: []playedRow{{Tick: 12, Ticks: 180}}, want: 192},
		{name: "next bar", played: []playedRow{{Tick: 0, Ticks: 193}}, want: 384},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := totalTicks(tt.played); got != tt.want {
				t.Fatalf("totalTicks() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSetVolumeAndPanEvents(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xC, Param: 0x30}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0x8, Param: 0x80}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 {
		t.Fatalf("events = %v, want two", events)
	}
	if events[0].Kind != tracker.EventSetVolume || events[0].Tick != 0 || events[0].Volume != 48 {
		t.Fatalf("volume event = %+v, want tick 0 value 48", events[0])
	}
	if events[1].Kind != tracker.EventSetPan || events[1].Tick != 12 || events[1].Pan != 0 {
		t.Fatalf("pan event = %+v, want tick 12 pan 0", events[1])
	}
}

func TestSampleLatchResetsVolume(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Effect: 0xC, Param: 0x10}
	project.Patterns[0].Cells[1] = tracker.Cell{Instrument: 1}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 428, Instrument: 1}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 {
		t.Fatalf("events = %v, want two", events)
	}
	if events[0].Kind != tracker.EventSetVolume || events[0].Volume != 16 {
		t.Fatalf("first event = %+v, want volume 16", events[0])
	}
	if events[1].Kind != tracker.EventNoteOn || events[1].Volume != 64 {
		t.Fatalf("note event = %+v, want volume 64", events[1])
	}
}

func TestEmptySamplePlanEvent(t *testing.T) {
	project := eventProject()
	project.Samples[1] = tracker.Sample{Index: 1, Volume: 64}
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Channels[0].Events) != 1 {
		t.Fatalf("events = %v, want one note", plan.Channels[0].Events)
	}
	if len(plan.UsedPairs) != 1 || plan.UsedPairs[0] != (tracker.Pair{Channel: 0, Sample: 1, Offset: 0}) {
		t.Fatalf("used pairs = %v, want channel 0 sample 1 offset 0", plan.UsedPairs)
	}
}

func TestNoteDurationUntilNextNote(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428, Instrument: 1}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 {
		t.Fatalf("events = %v, want two notes", events)
	}
	if events[0].Tick != 0 || events[0].Duration != 48 {
		t.Fatalf("first note = %+v, want tick 0 duration 48", events[0])
	}
	if events[1].Tick != 48 || events[1].Duration != 720 {
		t.Fatalf("second note = %+v, want tick 48 duration 720", events[1])
	}
}

func TestMonophonicCut(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428, Instrument: 1}

	plan, _ := Build(project, Options{})
	events := plan.Channels[0].Events
	if events[0].Tick+events[0].Duration != events[1].Tick {
		t.Fatalf("first note ends at %d, want %d", events[0].Tick+events[0].Duration, events[1].Tick)
	}
}

func TestNoteDetuneClamp(t *testing.T) {
	key, detune, clamped := applyDetune(200)
	if !clamped {
		t.Fatal("applyDetune(200) clamped = false, want true")
	}
	if key != 127 || detune != tracker.MaxDetuning {
		t.Fatalf("applyDetune(200) = key %d detune %v, want 127/%v", key, detune, tracker.MaxDetuning)
	}

	key, detune, clamped = applyDetune(-100)
	if !clamped {
		t.Fatal("applyDetune(-100) clamped = false, want true")
	}
	if key != 0 || detune != -tracker.MaxDetuning {
		t.Fatalf("applyDetune(-100) = key %d detune %v, want 0/%v", key, detune, -tracker.MaxDetuning)
	}
}

func TestNoteWithoutSampleWarning(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428}

	plan, diagnostics := Build(project, Options{})
	if !hasDiagnostic(diagnostics, "W_NOTE_WITHOUT_SAMPLE") {
		t.Fatalf("diagnostics = %v, want W_NOTE_WITHOUT_SAMPLE", diagnostics)
	}
	if len(plan.Channels[0].Events) != 0 {
		t.Fatalf("events = %v, want none", plan.Channels[0].Events)
	}
}

func TestNoteWithoutPeriodWarning(t *testing.T) {
	project := eventProject()
	state := newChannelState(0)
	_, ok, diagnostics := makeNoteEvent(project, &state, 1, 0, 0, 0, 0)
	if ok {
		t.Fatal("makeNoteEvent() ok = true, want false")
	}
	if !hasDiagnostic(diagnostics, "W_NOTE_WITHOUT_PERIOD") {
		t.Fatalf("diagnostics = %v, want W_NOTE_WITHOUT_PERIOD", diagnostics)
	}
}

func TestUsedPairsResolved(t *testing.T) {
	project := eventProject()
	project.Samples[2] = tracker.Sample{Index: 2, Volume: 64}
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428, Instrument: 2}

	plan, _ := Build(project, Options{})
	if len(plan.UsedPairs) != 2 {
		t.Fatalf("used pairs = %v, want two", plan.UsedPairs)
	}
	for _, pair := range plan.UsedPairs {
		if pair.Sample == 0 {
			t.Fatalf("used pair has sample 0: %v", pair)
		}
	}
}

func TestRowLimit(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}

	plan, diagnostics := Build(project, Options{MaxRows: 5})
	if !hasDiagnostic(diagnostics, "E_ROW_LIMIT") {
		t.Fatalf("diagnostics = %v, want E_ROW_LIMIT", diagnostics)
	}
	if len(plan.Channels) != 0 {
		t.Fatalf("channels = %v, want none", plan.Channels)
	}
}

func eventProject() *tracker.Project {
	project := orderProject([]int{0}, 1, 1)
	project.Samples = make([]tracker.Sample, 32)
	project.Samples[1] = tracker.Sample{Index: 1, Volume: 64, Length: 1}
	return project
}
