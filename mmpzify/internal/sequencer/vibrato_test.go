package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestTableValues(t *testing.T) {
	cases := []struct {
		pos  int
		want int8
	}{
		{pos: 0, want: 0},
		{pos: 16, want: 127},
		{pos: 32, want: 0},
		{pos: 48, want: -127},
	}
	for _, c := range cases {
		if got := vibTable[c.pos]; got != c.want {
			t.Fatalf("vibTable[%d] = %d, want %d", c.pos, got, c.want)
		}
	}
}

func TestTickZeroNoAdvance(t *testing.T) {
	state := channelState{period: 428}
	if got := vibratoTick(&state, 4, 8, 0); got != 428 {
		t.Fatalf("tick 0 period = %d, want 428", got)
	}
	if state.vibratoPos != 0 {
		t.Fatalf("tick 0 position = %d, want 0", state.vibratoPos)
	}
	if got := vibratoTick(&state, 4, 8, 1); got != 452 {
		t.Fatalf("tick 1 period = %d, want 452", got)
	}
	if state.vibratoPos != 4 {
		t.Fatalf("tick 1 position = %d, want 4", state.vibratoPos)
	}
}

func TestDepthScaling(t *testing.T) {
	cases := []struct {
		depth int
		want  int
	}{
		{depth: 1, want: 7},
		{depth: 8, want: 63},
		{depth: 16, want: 127},
	}
	for _, c := range cases {
		if got := vibratoDelta(16, c.depth); got != c.want {
			t.Fatalf("vibratoDelta(16,%d) = %d, want %d", c.depth, got, c.want)
		}
	}
}

func TestVibratoPosPersists(t *testing.T) {
	state := channelState{period: 428, effectMemory: map[string]int{}}
	if got := vibratoTick(&state, 4, 8, 1); got != 452 {
		t.Fatalf("first tick period = %d, want 452", got)
	}
	if got := vibratoTick(&state, 4, 8, 1); got != 473 {
		t.Fatalf("second tick period = %d, want 473", got)
	}
	if state.vibratoPos != 8 {
		t.Fatalf("position = %d, want 8", state.vibratoPos)
	}
	if state.period != 428 {
		t.Fatalf("base period = %d, want unchanged 428", state.period)
	}

	state2 := channelState{period: 428, noteActive: true, effectMemory: map[string]int{}}
	first, diagnostics := dispatchPitch(&state2, 0x4, 0x48, 6, 0, 0, 0, 0)
	if len(diagnostics) != 0 || len(first) != 6 {
		t.Fatalf("first dispatch = %+v diagnostics %v, want 6 points", first, diagnostics)
	}
	if state2.vibratoPos != 20 {
		t.Fatalf("dispatch position = %d, want 20", state2.vibratoPos)
	}
	recalled, diagnostics := dispatchPitch(&state2, 0x4, 0, 6, 0, 0, 0, 0)
	if len(diagnostics) != 0 || len(recalled) != 6 {
		t.Fatalf("recalled dispatch = %+v diagnostics %v, want 6 points", recalled, diagnostics)
	}
	if state2.vibratoPos != 40 {
		t.Fatalf("persisted position = %d, want 40", state2.vibratoPos)
	}
	if recalled[0].Period != 428 || recalled[1].Period != 473 {
		t.Fatalf("recalled periods = %d/%d, want 428/473 from persisted phase", recalled[0].Period, recalled[1].Period)
	}
	if recalled[1].Period == first[1].Period {
		t.Fatalf("recalled phase should differ from first row, both %d", recalled[1].Period)
	}
}

func TestVibratoEventPoints(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x4, Param: 0x48}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 {
		t.Fatalf("events = %+v, want one note", events)
	}
	points := events[0].DetunePoints
	if len(points) != 6 {
		t.Fatalf("detune points = %+v, want 6 vibrato points", points)
	}
	for i, tick := range []int{0, 2, 4, 6, 8, 10} {
		if points[i].Tick != tick || points[i].Prog != 1 {
			t.Fatalf("point %d = %+v, want tick %d prog 1", i, points[i], tick)
		}
	}
	if points[0].Value != 0 {
		t.Fatalf("tick 0 value = %v, want 0", points[0].Value)
	}
}
