package sequencer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/lmms"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestCutAtTick(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xC2}
	plan, _ := Build(project, Options{})
	events := plan.Channels[0].Events
	if len(events) != 1 {
		t.Fatalf("events = %v, want one note", events)
	}
	if !events[0].Cut || events[0].CutTick != 4 || events[0].Duration != 4 {
		t.Fatalf("note = %+v, want cut at tick 4 length 4", events[0])
	}
}

func TestCutAtZero(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xC0}
	plan, _ := Build(project, Options{})
	events := plan.Channels[0].Events
	if len(events) != 1 {
		t.Fatalf("events = %v, want one note", events)
	}
	if !events[0].Cut || events[0].CutTick != 0 || events[0].Duration != 1 {
		t.Fatalf("note = %+v, want cut at tick 0 length 1", events[0])
	}
}

func TestCutWritesZeroVolume(t *testing.T) {
	project := eventProject()
	project.Samples[1] = tracker.Sample{
		Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
	}
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xC0}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	dir := t.TempDir()
	output := filepath.Join(dir, "cut.mmp")
	if err := lmms.Export(plan, lmms.ExportOptions{
		OutputPath: output,
		SampleDir:  filepath.Join(dir, "samples"),
		SourceName: "cut",
		Interp:     1,
	}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `<note key="57" vol="0" pan="0" len="1" pos="0"/>`) {
		t.Fatalf("XML missing zero-volume note for cut at start\n%s", text)
	}
}

func TestCutGESpeedIgnored(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xE, Param: 0xC6}
	plan, diagnostics := Build(project, Options{})
	if hasDiagnostic(diagnostics, "W_NOTE_CUT") {
		t.Fatalf("diagnostics = %v, want no cut warning", diagnostics)
	}
	events := plan.Channels[0].Events
	if len(events) != 1 {
		t.Fatalf("events = %v, want one note", events)
	}
	if events[0].Cut || events[0].Duration != 768 {
		t.Fatalf("note = %+v, want uncut length 768", events[0])
	}
}

func TestCutAddsAmpZeroPoint(t *testing.T) {
	project := eventProject()
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1, Effect: 0xC, Param: 0x20}
	project.Patterns[0].Cells[1] = tracker.Cell{Effect: 0xE, Param: 0xC2}
	plan, diagnostics := Build(project, Options{})
	if hasError(diagnostics) {
		t.Fatalf("diagnostics = %v, want no error", diagnostics)
	}
	if len(plan.Automation) != 1 || len(plan.Automation[0].Amp) != 2 {
		t.Fatalf("automation = %+v, want base and cut amp points", plan.Automation)
	}
	amp := plan.Automation[0].Amp
	if amp[0].Tick != 0 || amp[0].Value != 50 || amp[0].Prog != 0 {
		t.Fatalf("base amp point = %+v, want tick 0 value 50 prog 0", amp[0])
	}
	if amp[1].Tick != 16 || amp[1].Value != 0 || amp[1].Prog != 0 {
		t.Fatalf("cut amp point = %+v, want tick 16 value 0 prog 0", amp[1])
	}
}
