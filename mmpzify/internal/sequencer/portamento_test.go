package sequencer

import (
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func Test1xxUpClamp(t *testing.T) {
	if got := slideUp(120, 20); got != 113 {
		t.Fatalf("slideUp(120,20) = %d, want 113", got)
	}
	if got := slideUp(200, 10); got != 190 {
		t.Fatalf("slideUp(200,10) = %d, want 190", got)
	}
}

func Test2xxDownClamp(t *testing.T) {
	if got := slideDown(850, 20); got != 856 {
		t.Fatalf("slideDown(850,20) = %d, want 856", got)
	}
	if got := slideDown(400, 10); got != 410 {
		t.Fatalf("slideDown(400,10) = %d, want 410", got)
	}
}

func Test3xxTargetReached(t *testing.T) {
	if got := toneSlide(500, 428, 100); got != 428 {
		t.Fatalf("toneSlide down = %d, want target 428", got)
	}
	if got := toneSlide(428, 500, 100); got != 500 {
		t.Fatalf("toneSlide up = %d, want 500", got)
	}
}

func TestE1xE2xTickZero(t *testing.T) {
	if got := fineSlideUp(120, 20); got != 113 {
		t.Fatalf("fineSlideUp(120,20) = %d, want 113", got)
	}
	if got := fineSlideDown(850, 20); got != 856 {
		t.Fatalf("fineSlideDown(850,20) = %d, want 856", got)
	}

	state := channelState{period: 428, noteActive: true, effectMemory: map[string]int{}}
	points, diagnostics := dispatchPitch(&state, 0xE, 0x14, 6, 0, 0, 0, 0)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(points) != 1 || points[0].Tick != 0 || points[0].Period != 424 || state.period != 424 {
		t.Fatalf("E1x points = %+v state period = %d, want tick0 period 424", points, state.period)
	}
	if len(state.effectMemory) != 0 {
		t.Fatalf("fine slide must have no memory: %v", state.effectMemory)
	}
}

func Test3xxExtendsNoteWithoutInstrument(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 856, Effect: 0x3, Param: 0x60}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Kind != tracker.EventNoteOn {
		t.Fatalf("events = %+v, want original note extended without retrigger", events)
	}
	note := events[0]
	if note.Tick != 0 || note.Duration < 1 {
		t.Fatalf("note = %+v, want tick 0 and extended duration", note)
	}
	if len(note.DetunePoints) < 2 {
		t.Fatalf("detune points = %+v, want slide points", note.DetunePoints)
	}
	last := note.DetunePoints[len(note.DetunePoints)-1]
	if math.Abs(last.Value+12) > 1e-6 {
		t.Fatalf("last detune = %v, want target -12 semitones for period 856", last.Value)
	}
}

func Test3xxInstrumentCreatesNoteAtCurrentPitch(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 856, Instrument: 1, Effect: 0x3, Param: 0x60}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 {
		t.Fatalf("events = %+v, want two notes", events)
	}
	second := events[1]
	if second.Key != 57 {
		t.Fatalf("second note key = %d, want current pitch key 57", second.Key)
	}
	last := second.DetunePoints[len(second.DetunePoints)-1]
	if math.Abs(last.Value+12) > 1e-6 {
		t.Fatalf("second note last detune = %v, want -12", last.Value)
	}
}
