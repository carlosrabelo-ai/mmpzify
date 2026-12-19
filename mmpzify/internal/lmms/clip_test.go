package lmms

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func TestTotalTicksRoundsToBar(t *testing.T) {
	tests := []struct {
		total int
		want  int
	}{
		{total: 0, want: 192},
		{total: 100, want: 192},
		{total: 192, want: 192},
		{total: 193, want: 384},
		{total: 768, want: 768},
	}
	for _, tt := range tests {
		plan := &tracker.Plan{TotalTicks: tt.total}
		if got := clipLength(plan); got != tt.want {
			t.Fatalf("clipLength(%d) = %d, want %d", tt.total, got, tt.want)
		}
	}
}

func TestSchema12TrailingSilenceNote(t *testing.T) {
	plan := noteTestPlan(64,
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 24, Channel: 0, Sample: 1, Key: 59, Volume: 64, SampleVolume: 64, Duration: 12},
	)
	plan.TotalTicks = 384
	text := exportNoteTestXML(t, plan)
	notes := parseNoteProject(t, text).Song.TrackContainer.Tracks[0].Pattern.Notes
	if len(notes) != 3 {
		t.Fatalf("notes = %d, want 2 sounding + 1 silent\n%s", len(notes), text)
	}
	last := notes[len(notes)-1]
	want := noteXML{Key: 0, Vol: 0, Pan: 0, Len: 1, Pos: 383}
	if last != want {
		t.Fatalf("trailing silence note = %+v, want %+v", last, want)
	}
	if !strings.Contains(text, `<note key="0" vol="0" pan="0" len="1" pos="383"/>`) {
		t.Fatalf("XML missing trailing silence note\n%s", text)
	}
}

func TestNoTrailingSilenceWhenEmpty(t *testing.T) {
	t.Run("track reaches total ticks", func(t *testing.T) {
		plan := noteTestPlan(64, tracker.Event{
			Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
			Key: 57, Volume: 64, SampleVolume: 64, Duration: 192,
		})
		text := exportNoteTestXML(t, plan)
		notes := parseNoteProject(t, text).Song.TrackContainer.Tracks[0].Pattern.Notes
		if len(notes) != 1 {
			t.Fatalf("notes = %d, want 1 with no silent note\n%s", len(notes), text)
		}
		if strings.Contains(text, `key="0" vol="0"`) {
			t.Fatalf("unexpected trailing silence note\n%s", text)
		}
	})

	t.Run("track ends after total ticks", func(t *testing.T) {
		plan := noteTestPlan(64, tracker.Event{
			Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
			Key: 57, Volume: 64, SampleVolume: 64, Duration: 500,
		})
		text := exportNoteTestXML(t, plan)
		notes := parseNoteProject(t, text).Song.TrackContainer.Tracks[0].Pattern.Notes
		if len(notes) != 1 {
			t.Fatalf("notes = %d, want 1 with no silent note\n%s", len(notes), text)
		}
	})

	t.Run("empty track pattern", func(t *testing.T) {
		plan := noteTestPlan(64)
		plan.TotalTicks = 192
		sample := plan.Project.Samples[1]
		path := filepath.Join(t.TempDir(), "empty.xml")
		writer, err := NewWriter(path, 0)
		if err != nil {
			t.Fatalf("NewWriter() error = %v", err)
		}
		track := trackSpec{Channel: 0, Sample: 1, Name: "Channel 1", Data: &sample}
		if err := writer.OpenTag("root"); err != nil {
			t.Fatalf("OpenTag() error = %v", err)
		}
		if err := writeInstrumentTrack(writer, plan, ExportOptions{Interp: 1}, track, automationSpec{}); err != nil {
			t.Fatalf("writeInstrumentTrack() error = %v", err)
		}
		if err := writer.CloseTag(); err != nil {
			t.Fatalf("CloseTag() error = %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		text := string(data)
		if !strings.Contains(text, `<pattern type="1" name="Channel 1" pos="0" muted="0" steps="16"/>`) {
			t.Fatalf("empty track pattern should stay empty\n%s", text)
		}
		if strings.Contains(text, "<note") {
			t.Fatalf("empty track must not contain notes\n%s", text)
		}
	})
}
