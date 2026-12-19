package sequencer

import (
	"math"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestE3xToggleAndPersistence(t *testing.T) {
	state := unsupportedProject()
	if _, diagnostics := dispatchPitch(state, 0xE, 0x31, 6, 0, 0, 0, 0); len(diagnostics) != 0 {
		t.Fatalf("E31 diagnostics = %+v, want none", diagnostics)
	}
	if !state.glissando {
		t.Fatal("glissando = false, want true after E31")
	}
	if _, diagnostics := dispatchPitch(state, 0xE, 0x30, 6, 0, 0, 0, 0); len(diagnostics) != 0 {
		t.Fatalf("E30 diagnostics = %+v, want none", diagnostics)
	}
	if state.glissando || state.slidePeriod != 0 {
		t.Fatalf("state after E30 = glissando:%v slidePeriod:%d, want false/0", state.glissando, state.slidePeriod)
	}

	inactive := &channelState{effectMemory: map[string]int{}}
	if _, diagnostics := dispatchPitch(inactive, 0xE, 0x31, 6, 0, 0, 0, 0); len(diagnostics) != 0 {
		t.Fatalf("inactive E31 diagnostics = %+v, want none", diagnostics)
	}
	if !inactive.glissando {
		t.Fatal("inactive E31 glissando = false, want stored flag true")
	}
}

func TestGlissandoSemitoneSteps(t *testing.T) {
	state := unsupportedProject()
	state.glissando = true
	periods, diagnostics := dispatchPitch(state, 0x3, 10, 6, 381, 0, 0, 0)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	want := []int{428, 428, 404, 404, 381, 381}
	if len(periods) != len(want) {
		t.Fatalf("periods = %+v, want %d ticks", periods, len(want))
	}
	for i, point := range periods {
		if point.Tick != i || point.Period != want[i] {
			t.Fatalf("period tick %d = %d, want %d", point.Tick, point.Period, want[i])
		}
	}
	if state.period != 381 || state.slidePeriod != 381 {
		t.Fatalf("state period/slidePeriod = %d/%d, want 381/381", state.period, state.slidePeriod)
	}

	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0x31}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 381, Effect: 0x3, Param: 10}
	plan, buildDiagnostics := Build(project, Options{})
	if hasError(buildDiagnostics) {
		t.Fatalf("diagnostics = %+v, want no error", buildDiagnostics)
	}
	note := plan.Channels[0].Events[0]
	if note.Kind != tracker.EventNoteOn {
		t.Fatalf("event = %+v, want NoteOn", note)
	}
	foundRowPoints := 0
	for _, point := range note.DetunePoints {
		if point.Tick < 24 {
			continue
		}
		foundRowPoints++
		if point.Prog != 0 {
			t.Fatalf("glissando point = %+v, want prog 0", point)
		}
	}
	if foundRowPoints != 6 {
		t.Fatalf("glissando row points = %d, want 6; points = %+v", foundRowPoints, note.DetunePoints)
	}
	last := note.DetunePoints[len(note.DetunePoints)-1]
	if math.Abs(last.Value-detuneForPeriod(381, note.Key)) > 1e-9 {
		t.Fatalf("last detune = %v, want %v", last.Value, detuneForPeriod(381, note.Key))
	}
}

func TestGlissandoIgnoresNonPortamento(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0x31}
	project.Patterns[0].Cells[2] = tracker.Cell{Effect: 0x1, Param: 10}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %+v, want no error", diagnostics)
	}
	note := plan.Channels[0].Events[0]
	if len(note.DetunePoints) < 2 {
		t.Fatalf("detune points = %+v, want slide points", note.DetunePoints)
	}
	for _, point := range note.DetunePoints {
		if point.Tick >= 24 && point.Prog != 1 {
			t.Fatalf("1xx point after E31 = %+v, want prog 1 (smooth slide)", point)
		}
	}
	last := note.DetunePoints[len(note.DetunePoints)-1]
	wantLast := detuneForPeriod(378, note.Key)
	if math.Abs(last.Value-wantLast) > 1e-9 {
		t.Fatalf("last detune = %v, want %v", last.Value, wantLast)
	}
}
