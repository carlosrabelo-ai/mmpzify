package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestE5xDetuneOffset(t *testing.T) {
	cases := []struct {
		finetune       int
		sampleFinetune int
		want           float64
	}{
		{finetune: 0, sampleFinetune: 0, want: 0},
		{finetune: 7, sampleFinetune: 0, want: 0.875},
		{finetune: 8, sampleFinetune: 0, want: -1},
		{finetune: 0x0F, sampleFinetune: 0, want: -0.125},
		{finetune: 0x0F, sampleFinetune: -8, want: 0.875},
	}
	for _, c := range cases {
		if got := finetuneOffset(c.finetune, c.sampleFinetune); got != c.want {
			t.Fatalf("finetuneOffset(%#x,%d) = %v, want %v", c.finetune, c.sampleFinetune, got, c.want)
		}
	}
}

func TestE5xZeroValid(t *testing.T) {
	if got := finetuneOffset(0, 4); got != -0.5 {
		t.Fatalf("finetuneOffset(0,4) = %v, want -0.5 (zero is a valid finetune)", got)
	}

	project := eventProject()
	project.Samples[1].Finetune = -8
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x50}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Kind != tracker.EventNoteOn {
		t.Fatalf("events = %+v, want one note", events)
	}
	if events[0].Key != 58 || events[0].Detune != 0 {
		t.Fatalf("note = key %d detune %v, want key 58 detune 0 from E50 offset +1", events[0].Key, events[0].Detune)
	}
}

func TestE5xAppliesToCurrentAndLaterNotes(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x54}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[2] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0x50}

	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 3 {
		t.Fatalf("events = %+v, want three notes", events)
	}
	if events[0].Key != 58 || events[0].Detune != -0.5 {
		t.Fatalf("first note = key %d detune %v, want key 58 detune -0.5", events[0].Key, events[0].Detune)
	}
	if events[1].Key != 58 || events[1].Detune != -0.5 {
		t.Fatalf("second note = key %d detune %v, want persisted 0.5 detune", events[1].Key, events[1].Detune)
	}
	if events[2].Key != 57 || events[2].Detune != 0 {
		t.Fatalf("third note = key %d detune %v, want reset key 57 detune 0", events[2].Key, events[2].Detune)
	}
}
