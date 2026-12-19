package sequencer

import (
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestRetriggerEveryX(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x92}
	plan, _ := Build(project, Options{})
	events := plan.Channels[0].Events
	if len(events) != 3 {
		t.Fatalf("events = %+v, want note plus two retriggers", events)
	}
	for i, want := range []int{0, 4, 8} {
		if events[i].Kind != tracker.EventNoteOn || events[i].Tick != want {
			t.Fatalf("event %d = %+v, want note at tick %d", i, events[i], want)
		}
	}
	if events[0].Duration != 4 || events[1].Duration != 4 {
		t.Fatalf("durations = %d/%d, want 4/4", events[0].Duration, events[1].Duration)
	}
}

func TestRetriggerCopiesState(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 425, Instrument: 1, Effect: 0x0, Param: 0x47}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0x8, Param: 0xC0}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[3] = tracker.Cell{Effect: 0xE, Param: 0x92}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	var notes []tracker.Event
	for _, event := range plan.Channels[0].Events {
		if event.Kind == tracker.EventNoteOn {
			notes = append(notes, event)
		}
	}
	if len(notes) != 3 {
		t.Fatalf("notes = %+v, want base plus two retriggers", notes)
	}
	base := notes[0]
	if len(base.DetunePoints) == 0 {
		t.Fatalf("base DetunePoints = %+v, want arpeggio points", base.DetunePoints)
	}
	for i, tick := range []int{40, 44} {
		retrigger := notes[i+1]
		if retrigger.Tick != tick || retrigger.Volume != 32 {
			t.Fatalf("retrigger %d = %+v, want tick %d volume 32", i, retrigger, tick)
		}
		if retrigger.Sample != base.Sample || retrigger.Period != base.Period || retrigger.Key != base.Key ||
			math.Abs(retrigger.Detune-base.Detune) > 1e-9 || retrigger.Offset != base.Offset ||
			retrigger.Pan != base.Pan || retrigger.SampleVolume != base.SampleVolume {
			t.Fatalf("retrigger %d state copy = %+v, want copied base fields %+v", i, retrigger, base)
		}
		if retrigger.Cut || retrigger.CutTick != 0 || retrigger.DetunePoints != nil || retrigger.Duration < 1 {
			t.Fatalf("retrigger %d resets = %+v, want uncut nil detune recomputed duration", i, retrigger)
		}
	}
}

func TestRetriggerZeroNoop(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x90}
	plan, _ := Build(project, Options{})
	events := plan.Channels[0].Events
	if len(events) != 1 {
		t.Fatalf("events = %+v, want one note", events)
	}
}

func TestRetriggerGESpeedWarning(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x96}
	plan, diagnostics := Build(project, Options{})
	if !hasDiagnostic(diagnostics, "W_RETRIGGER_OUT_OF_ROW") {
		t.Fatalf("diagnostics = %v, want W_RETRIGGER_OUT_OF_ROW", diagnostics)
	}
	if len(plan.Channels[0].Events) != 1 {
		t.Fatalf("events = %+v, want no retrigger", plan.Channels[0].Events)
	}
}
