package sequencer

import (
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestCellVolumeBeforeNote(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	project.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Volume: 32, VolumeSet: true,
	}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Channels[0].Events) != 2 {
		t.Fatalf("events = %+v, want EventSetVolume and NoteOn", plan.Channels[0].Events)
	}
	volumeEvent := plan.Channels[0].Events[0]
	if volumeEvent.Kind != tracker.EventSetVolume || volumeEvent.Tick != 0 || volumeEvent.Volume != 32 ||
		volumeEvent.SourcePattern != 0 || volumeEvent.SourceRow != 0 {
		t.Fatalf("volume event = %+v, want EventSetVolume at tick 0 volume 32", volumeEvent)
	}
	note := plan.Channels[0].Events[1]
	if note.Kind != tracker.EventNoteOn || note.Volume != 32 {
		t.Fatalf("note event = %+v, want NoteOn with volume 32", note)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 1 {
		t.Fatalf("automation = %+v, want one amp point", plan.Automation)
	}
	amp := plan.Automation[0].Amp[0]
	if amp.Tick != 0 || amp.Value != ampValue(32) || amp.Prog != 1 {
		t.Fatalf("amp point = %+v, want tick 0 value %v prog 1", amp, ampValue(32))
	}
}

func TestCellVolumeWithoutNotePersists(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatS3M
	project.Patterns[0].Cells[0] = tracker.Cell{Volume: 20, VolumeSet: true}
	project.Patterns[0].Cells[1] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 2 || events[0].Kind != tracker.EventSetVolume || events[0].Volume != 20 {
		t.Fatalf("events = %+v, want EventSetVolume volume 20 followed by note", events)
	}
	if events[1].Kind != tracker.EventNoteOn || events[1].Volume != 20 {
		t.Fatalf("note event = %+v, want volume 20", events[1])
	}
	if len(plan.Automation) != 0 {
		t.Fatalf("automation = %+v, want none when no note is active", plan.Automation)
	}
}

func TestS3MOrderMarkerSkipped(t *testing.T) {
	project := orderProject([]int{0, 0xFE, 1}, 2, 1)
	project.Format = tracker.FormatS3M
	played, diagnostics := simulateOrder(project, Options{})
	if hasDiagnostic(diagnostics, "W_BAD_ORDER_ENTRY") {
		t.Fatalf("diagnostics = %+v, must not warn on S3M 0xFE skip marker", diagnostics)
	}
	if len(played) != 128 {
		t.Fatalf("played rows = %d, want 128", len(played))
	}
	if played[64].Order != 2 || played[64].Row != 0 {
		t.Fatalf("row 64 = %+v, want order 2 row 0", played[64])
	}
}

func TestMODCellVolumeUnchanged(t *testing.T) {
	project := eventProject()
	project.Format = tracker.FormatMOD
	project.Patterns[0].Cells[0] = tracker.Cell{
		Note: 428, Instrument: 1, Volume: 17, VolumeSet: false,
	}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 || events[0].Kind != tracker.EventNoteOn || events[0].Volume != 64 {
		t.Fatalf("events = %+v, want only NoteOn with default volume 64", events)
	}
	if len(plan.Automation) != 0 {
		t.Fatalf("automation = %+v, want none for VolumeSet=false", plan.Automation)
	}
}
