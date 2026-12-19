package lmms

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func exportTempoXML(t *testing.T, plan *tracker.Plan) string {
	t.Helper()
	dir := t.TempDir()
	output := filepath.Join(dir, "tempo.mmp")
	if err := Export(plan, ExportOptions{
		OutputPath: output,
		SampleDir:  filepath.Join(dir, "samples"),
		SourceName: "tempo",
		Interp:     1,
	}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	return string(data)
}

func tempoPlan(points ...tracker.TempoPoint) *tracker.Plan {
	return &tracker.Plan{
		Project:    &tracker.Project{},
		Tempo:      points,
		TotalTicks: 768,
	}
}

func TestStaticBPMAttribute(t *testing.T) {
	text := exportTempoXML(t, tempoPlan(tracker.TempoPoint{Tick: 0, BPM: 125, BPMLmms: 125}))
	if !strings.Contains(text, `<head bpm="125" timesig_numerator="4" timesig_denominator="4" mastervol="100" masterpitch="0"/>`) {
		t.Fatalf("XML missing static head bpm\n%s", text)
	}
	if strings.Contains(text, `<bpm id=`) || strings.Contains(text, "AUTO Tempo") {
		t.Fatalf("static tempo should not emit automation\n%s", text)
	}

	noTempo := exportTempoXML(t, &tracker.Plan{Project: &tracker.Project{}})
	if !strings.Contains(noTempo, `<head bpm="125" `) {
		t.Fatalf("no-tempo head should default to 125\n%s", noTempo)
	}

	legacy := exportTempoXML(t, tempoPlan(tracker.TempoPoint{Tick: 0, BPM: 140}))
	if !strings.Contains(legacy, `<head bpm="140" `) {
		t.Fatalf("BPM-only tempo point should fall back to BPM\n%s", legacy)
	}
}

func TestChangingBPMAutomation(t *testing.T) {
	plan := tempoPlan(
		tracker.TempoPoint{Tick: 0, BPM: 125, BPMLmms: 125},
		tracker.TempoPoint{Tick: 768, BPM: 150, BPMLmms: 150},
	)
	text := exportTempoXML(t, plan)
	head := `<head timesig_numerator="4" timesig_denominator="4" mastervol="100" masterpitch="0">` +
		`<bpm id="2001" value="125" scale_type="linear"/></head>`
	if !strings.Contains(text, head) {
		t.Fatalf("XML missing automated head %q\n%s", head, text)
	}
	if strings.Contains(text, `<head bpm=`) {
		t.Fatalf("automated head must omit bpm attribute\n%s", text)
	}
	tempoTrack := `<track type="5" name="AUTO Tempo" solo="0" muted="0">` +
		`<automationtrack/>` +
		`<automationpattern pos="0" len="768" name="bpm" prog="0" tens="0" mute="0">` +
		`<time pos="0" value="125"/><time pos="768" value="150"/><object id="2001"/>` +
		`</automationpattern></track>`
	if !strings.Contains(text, tempoTrack) {
		t.Fatalf("XML missing tempo track %q\n%s", tempoTrack, text)
	}

	withTrack := noteTestPlan(64, tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Volume: 64, SampleVolume: 64, Duration: 12,
	})
	withTrack.Tempo = plan.Tempo
	withTrack.TotalTicks = 768
	tracked := exportTempoXML(t, withTrack)
	if strings.LastIndex(tracked, `<track type="5"`) < strings.LastIndex(tracked, `<track type="0"`) {
		t.Fatalf("AUTO Tempo must be the last track\n%s", tracked)
	}
	if !strings.Contains(tracked, `<time pos="0" value="125"/>`) {
		t.Fatalf("tempo values should use BPMLmms\n%s", tracked)
	}
}

func TestObjectIDResolves(t *testing.T) {
	plan := tempoPlan(
		tracker.TempoPoint{Tick: 0, BPM: 125, BPMLmms: 125},
		tracker.TempoPoint{Tick: 768, BPM: 150, BPMLmms: 150},
	)
	text := exportTempoXML(t, plan)
	if strings.Count(text, `<bpm id="2001"`) != 1 {
		t.Fatalf("bpm model count = %d, want 1\n%s", strings.Count(text, `<bpm id="2001"`), text)
	}
	if strings.Count(text, `<object id="2001"/>`) != 1 {
		t.Fatalf("automation object count = %d, want 1\n%s", strings.Count(text, `<object id="2001"/>`), text)
	}
}

func TestTempoAutomationLength(t *testing.T) {
	tests := []struct {
		name       string
		totalTicks int
		points     []tracker.TempoPoint
		want       int
	}{
		{
			name:       "total ticks larger",
			totalTicks: 192,
			points:     []tracker.TempoPoint{{Tick: 0}, {Tick: 48}},
			want:       192,
		},
		{
			name:       "last point larger",
			totalTicks: 192,
			points:     []tracker.TempoPoint{{Tick: 0}, {Tick: 384}},
			want:       384,
		},
		{
			name:       "equal",
			totalTicks: 768,
			points:     []tracker.TempoPoint{{Tick: 0}, {Tick: 768}},
			want:       768,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := &tracker.Plan{TotalTicks: tt.totalTicks, Tempo: tt.points}
			if got := tempoAutomationLength(plan, tt.points); got != tt.want {
				t.Fatalf("tempoAutomationLength() = %d, want %d", got, tt.want)
			}
		})
	}

	plan := tempoPlan(
		tracker.TempoPoint{Tick: 0, BPMLmms: 125},
		tracker.TempoPoint{Tick: 48, BPMLmms: 140.5},
	)
	plan.TotalTicks = 192
	text := exportTempoXML(t, plan)
	if !strings.Contains(text, `<automationpattern pos="0" len="192" name="bpm" prog="0" tens="0" mute="0">`) {
		t.Fatalf("XML missing len 192\n%s", text)
	}
	if !strings.Contains(text, `<time pos="48" value="140.5"/>`) {
		t.Fatalf("XML missing formatted tempo value\n%s", text)
	}
}
