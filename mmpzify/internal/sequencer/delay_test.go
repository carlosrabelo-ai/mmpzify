package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestDelayShiftsTick(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xD2}
	plan, _ := Build(project, Options{})
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Tick != 4 || events[0].Key != 57 {
		t.Fatalf("events = %+v, want note at tick 4 key 57", events)
	}
}

func TestDelayGESpeedDropped(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xD6}
	plan, diagnostics := Build(project, Options{})
	if !hasDiagnostic(diagnostics, "W_NOTE_DELAY_DROPPED") {
		t.Fatalf("diagnostics = %v, want W_NOTE_DELAY_DROPPED", diagnostics)
	}
	if len(plan.Channels[0].Events) != 0 {
		t.Fatalf("events = %+v, want dropped note", plan.Channels[0].Events)
	}
}

func TestDelayZeroImmediate(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xD0}
	plan, diagnostics := Build(project, Options{})
	if hasDiagnostic(diagnostics, "W_NOTE_DELAY_DROPPED") {
		t.Fatalf("diagnostics = %v, want no delay warning for D0", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Tick != 0 {
		t.Fatalf("events = %+v, want immediate note", events)
	}
}

func TestDelayPreservesNoteFieldsAndRowTiming(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 425, Instrument: 1, Effect: 0xE, Param: 0xD3}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	// Row 1 starts at tick 12; delay 3 at speed 6 -> 12 + 3*12/6 = 18.
	var delayed *tracker.Event
	for i := range plan.Channels[0].Events {
		event := &plan.Channels[0].Events[i]
		if event.Kind == tracker.EventNoteOn && event.Tick == 18 {
			delayed = event
		}
	}
	if delayed == nil {
		t.Fatalf("events = %+v, want delayed note at tick 18", plan.Channels[0].Events)
	}
	if delayed.Key != 57 || delayed.Sample != 1 || delayed.Volume != 32 || delayed.Pan != 0 {
		t.Fatalf("delayed note = %+v, want key 57 sample 1 volume 32 pan 0", delayed)
	}
	if len(plan.Tempo) == 0 || plan.Tempo[0].Tick != 0 {
		t.Fatalf("tempo = %+v, want unchanged row timing", plan.Tempo)
	}
}
