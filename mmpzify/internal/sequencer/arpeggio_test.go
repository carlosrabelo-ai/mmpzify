package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestPhaseCycle(t *testing.T) {
	points := arpeggioDetunes(0, 4, 7, 6)
	want := []float64{0, 4, 7, 0, 4, 7}
	if len(points) != len(want) {
		t.Fatalf("points = %v, want %v", points, want)
	}
	for i, value := range want {
		if points[i].Tick != i || points[i].Value != value || points[i].Prog != 0 {
			t.Fatalf("point %d = %+v, want tick %d value %v prog 0", i, points[i], i, value)
		}
	}
}

func TestZeroZeroNoop(t *testing.T) {
	if points := arpeggioDetunes(0.25, 0, 0, 6); points != nil {
		t.Fatalf("points = %v, want nil", points)
	}
}

func TestArpeggioNoRetrigger(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0, Param: 0x47}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Kind != tracker.EventNoteOn {
		t.Fatalf("events = %+v, want single arpeggiated note with no retrigger", events)
	}
	note := events[0]
	if note.Tick != 0 || note.Duration < 1 {
		t.Fatalf("note = %+v, want tick 0 and duration preserved", note)
	}
	// Base event.Detune at tick 0 plus six arpeggio points starting at row 1 (tick 12).
	if len(note.DetunePoints) != 7 {
		t.Fatalf("detune points = %+v, want base + 6 arpeggio points", note.DetunePoints)
	}
	wantTicks := []int{0, 12, 14, 16, 18, 20, 22}
	wantValues := []float64{note.Detune, note.Detune, note.Detune + 4, note.Detune + 7, note.Detune, note.Detune + 4, note.Detune + 7}
	wantProgs := []int{1, 0, 0, 0, 0, 0, 0}
	for i, tick := range wantTicks {
		point := note.DetunePoints[i]
		if point.Tick != tick || point.Value != wantValues[i] || point.Prog != wantProgs[i] {
			t.Fatalf("point %d = %+v, want tick %d value %v prog %d", i, point, tick, wantValues[i], wantProgs[i])
		}
	}
}

func TestArpeggioSameRowPoints(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0, Param: 0x47}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 {
		t.Fatalf("events = %+v, want one note", events)
	}
	note := events[0]
	if len(note.DetunePoints) != 6 {
		t.Fatalf("detune points = %+v, want 6 arpeggio points", note.DetunePoints)
	}
	wantTicks := []int{0, 2, 4, 6, 8, 10}
	for i, tick := range wantTicks {
		if note.DetunePoints[i].Tick != tick || note.DetunePoints[i].Prog != 0 {
			t.Fatalf("point %d = %+v, want tick %d prog 0", i, note.DetunePoints[i], tick)
		}
	}
}
