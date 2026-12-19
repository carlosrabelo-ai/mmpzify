package lmms

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

type noteXML struct {
	Key int `xml:"key,attr"`
	Vol int `xml:"vol,attr"`
	Pan int `xml:"pan,attr"`
	Len int `xml:"len,attr"`
	Pos int `xml:"pos,attr"`
}

type projectXML struct {
	Song struct {
		TrackContainer struct {
			Tracks []struct {
				Name    string `xml:"name,attr"`
				Pattern struct {
					Name  string    `xml:"name,attr"`
					Notes []noteXML `xml:"note"`
				} `xml:"pattern"`
			} `xml:"track"`
		} `xml:"trackcontainer"`
	} `xml:"song"`
}

func noteTestPlan(sampleVolume int, events ...tracker.Event) *tracker.Plan {
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, Length: 1, PCM: []byte{0},
		BitDepth: 8, Channels: 1, Rate: 8287, Volume: sampleVolume,
	}
	return &tracker.Plan{
		Project:    &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs:  []tracker.Pair{{Channel: 0, Sample: 1}},
		Channels:   []tracker.ChannelPlan{{Index: 0, Events: events}},
		TotalTicks: 192,
	}
}

func exportNoteTestXML(t *testing.T, plan *tracker.Plan) string {
	t.Helper()
	dir := t.TempDir()
	output := filepath.Join(dir, "notes.mmp")
	if err := Export(plan, ExportOptions{
		OutputPath: output,
		SampleDir:  filepath.Join(dir, "samples"),
		SourceName: "notes",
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

func parseNoteProject(t *testing.T, text string) projectXML {
	t.Helper()
	var project projectXML
	if err := xml.Unmarshal([]byte(text), &project); err != nil {
		t.Fatalf("Unmarshal() error = %v\n%s", err, text)
	}
	return project
}

func soundingNotes(notes []noteXML) []noteXML {
	out := make([]noteXML, 0, len(notes))
	for _, note := range notes {
		if note.Vol > 0 {
			out = append(out, note)
		}
	}
	return out
}

func TestSchema12NoteAttributes(t *testing.T) {
	plan := noteTestPlan(64,
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 24, Channel: 0, Sample: 1, Key: 59, Volume: 64, SampleVolume: 64, Duration: 12},
	)
	text := exportNoteTestXML(t, plan)
	notes := soundingNotes(parseNoteProject(t, text).Song.TrackContainer.Tracks[0].Pattern.Notes)
	if len(notes) != 2 {
		t.Fatalf("notes = %d, want 2\n%s", len(notes), text)
	}
	if notes[0] != (noteXML{Key: 57, Vol: 100, Pan: 0, Len: 12, Pos: 0}) {
		t.Fatalf("note 0 = %+v, want key 57 vol 100 pan 0 len 12 pos 0", notes[0])
	}
	if notes[1] != (noteXML{Key: 59, Vol: 100, Pan: 0, Len: 12, Pos: 24}) {
		t.Fatalf("note 1 = %+v, want key 59 vol 100 pan 0 len 12 pos 24", notes[1])
	}
	for _, want := range []string{
		`<note key="57" vol="100" pan="0" len="12" pos="0"/>`,
		`<note key="59" vol="100" pan="0" len="12" pos="24"/>`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("XML missing %q\n%s", want, text)
		}
	}
	if strings.Contains(text, `<note type=`) {
		t.Fatalf("schema 1.2 notes must omit type attribute\n%s", text)
	}
}

func TestNoteOrdering(t *testing.T) {
	plan := noteTestPlan(64,
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 24, Channel: 0, Sample: 1, Key: 59, Volume: 64, SampleVolume: 64, Duration: 12},
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
		tracker.Event{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 58, Volume: 32, SampleVolume: 64, Duration: 12},
	)
	text := exportNoteTestXML(t, plan)
	notes := soundingNotes(parseNoteProject(t, text).Song.TrackContainer.Tracks[0].Pattern.Notes)
	if len(notes) != 3 {
		t.Fatalf("notes = %d, want 3\n%s", len(notes), text)
	}
	if notes[0].Pos != 0 || notes[0].Key != 57 || notes[1].Pos != 0 || notes[1].Key != 58 || notes[2].Pos != 24 {
		t.Fatalf("notes = %+v, want pos0 key57, pos0 key58, pos24", notes)
	}
}

func TestStaticNoteVolume(t *testing.T) {
	tests := []struct {
		name         string
		sampleVolume int
		eventVolume  float64
		want         string
	}{
		{name: "fractional rounded half away", sampleVolume: 32, eventVolume: 48, want: `vol="38"`},
		{name: "full", sampleVolume: 64, eventVolume: 64, want: `vol="100"`},
		{name: "zero", sampleVolume: 0, eventVolume: 64, want: `vol="0"`},
		{name: "clamp high", sampleVolume: 100, eventVolume: 100, want: `vol="100"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := noteTestPlan(tt.sampleVolume,
				tracker.Event{
					Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57,
					Volume: tt.eventVolume, SampleVolume: float64(tt.sampleVolume), Duration: 12,
				},
			)
			text := exportNoteTestXML(t, plan)
			if !strings.Contains(text, `<note key="57" `+tt.want+` pan="0" len="12" pos="0"/>`) {
				t.Fatalf("XML missing %q\n%s", tt.want, text)
			}
		})
	}
}

func TestMinimumNoteDuration(t *testing.T) {
	for _, duration := range []int{0, -5} {
		plan := noteTestPlan(64,
			tracker.Event{
				Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57,
				Volume: 64, SampleVolume: 64, Duration: duration,
			},
		)
		text := exportNoteTestXML(t, plan)
		if !strings.Contains(text, `<note key="57" vol="100" pan="0" len="1" pos="0"/>`) {
			t.Fatalf("duration %d: XML missing len 1\n%s", duration, text)
		}
	}
}
