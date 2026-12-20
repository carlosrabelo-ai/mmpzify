package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestModToLMMSMapping(t *testing.T) {
	cases := []struct {
		input int
		want  int
	}{
		{input: 0, want: -100},
		{input: 64, want: -50},
		{input: 128, want: 0},
		{input: 192, want: 50},
		{input: 255, want: 100},
	}
	for _, c := range cases {
		if got := panLMMS(c.input); got != c.want {
			t.Fatalf("panLMMS(%d) = %d, want %d", c.input, got, c.want)
		}
	}
}

func TestE8xMapping(t *testing.T) {
	cases := []struct {
		nibble int
		want   int
	}{
		{nibble: 0, want: -100},
		{nibble: 15, want: 100},
	}
	for _, c := range cases {
		if got := e8xPan(c.nibble); got != c.want {
			t.Fatalf("e8xPan(%d) = %d, want %d", c.nibble, got, c.want)
		}
	}
}

func TestPanMidNoteAutomation(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0x8, Param: 0xC0}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Pan) != 1 {
		t.Fatalf("automation = %+v, want one pan point", plan.Automation)
	}
	pan := plan.Automation[0].Pan[0]
	if pan.Tick != 12 || pan.Value != 50 || pan.Prog != 0 {
		t.Fatalf("pan point = %+v, want tick 12 value 50 prog 0", pan)
	}
	var sawSetPan bool
	for _, event := range plan.Channels[0].Events {
		if event.Kind == tracker.EventSetPan && event.Tick == 12 && event.Pan == 50 {
			sawSetPan = true
		}
	}
	if !sawSetPan {
		t.Fatalf("events = %+v, want EventSetPan at tick 12 pan 50", plan.Channels[0].Events)
	}
}

func TestPanNoteUsesRowPan(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0x8, Param: 0x40}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 0 {
		t.Fatalf("automation = %+v, want no pan automation when note is created", plan.Automation)
	}
	events := plan.Channels[0].Events
	if len(events) == 0 || events[0].Kind != tracker.EventNoteOn || events[0].Pan != -50 {
		t.Fatalf("events = %+v, want note with pan -50", events)
	}
}

func TestInitialChannelPan(t *testing.T) {
	project := eventProject()
	project.ChannelPan = []int{-100}
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) == 0 || events[0].Kind != tracker.EventNoteOn || events[0].Pan != -100 {
		t.Fatalf("events = %+v, want note with initial pan -100", events)
	}

	clamped := eventProject()
	clamped.ChannelPan = []int{150}
	clamped.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	plan, _ = Build(clamped, Options{})
	if events := plan.Channels[0].Events; len(events) == 0 || events[0].Pan != 100 {
		t.Fatalf("clamped events = %+v, want note pan 100", events)
	}
}

func TestModChannelPanNil(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatMOD
	project.ChannelPan = nil
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) == 0 || events[0].Kind != tracker.EventNoteOn || events[0].Pan != 0 {
		t.Fatalf("events = %+v, want note with pan 0", events)
	}
}

func TestExplicitPanOverridesInitial(t *testing.T) {
	project := eventProject()
	project.ChannelPan = []int{-100}
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0x8, Param: 0xC0}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) < 3 {
		t.Fatalf("events = %+v, want note, set-pan, note", events)
	}
	if events[0].Kind != tracker.EventNoteOn || events[0].Pan != -100 {
		t.Fatalf("first event = %+v, want note pan -100", events[0])
	}
	if events[1].Kind != tracker.EventSetPan || events[1].Pan != 50 {
		t.Fatalf("second event = %+v, want set-pan 50", events[1])
	}
	if events[2].Kind != tracker.EventNoteOn || events[2].Pan != 50 {
		t.Fatalf("third event = %+v, want note pan 50", events[2])
	}
}

func TestE8xMidNoteAutomation(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0x8F}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Pan) != 1 {
		t.Fatalf("automation = %+v, want pan automation point", plan.Automation)
	}
	point := plan.Automation[0].Pan[0]
	if point.Tick != 12 || point.Value != 100 || point.Prog != 0 {
		t.Fatalf("E8x pan point = %+v, want tick 12 value 100 prog 0", point)
	}
}
