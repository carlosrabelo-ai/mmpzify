package lmms

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

type automationModelXML struct {
	ID        int     `xml:"id,attr"`
	Value     float64 `xml:"value,attr"`
	ScaleType string  `xml:"scale_type,attr"`
}

type automationTimeXML struct {
	Pos   int     `xml:"pos,attr"`
	Value float64 `xml:"value,attr"`
}

type automationProjectXML struct {
	Song struct {
		TrackContainer struct {
			Tracks []struct {
				Type            string `xml:"type,attr"`
				Name            string `xml:"name,attr"`
				InstrumentTrack struct {
					Pan        automationModelXML `xml:"pan"`
					Instrument struct {
						AudioFileProcessor struct {
							Amp automationModelXML `xml:"amp"`
						} `xml:"audiofileprocessor"`
					} `xml:"instrument"`
				} `xml:"instrumenttrack"`
				Pattern struct {
					Notes []noteXML `xml:"note"`
				} `xml:"pattern"`
				AutomationPattern struct {
					Name   string              `xml:"name,attr"`
					Prog   int                 `xml:"prog,attr"`
					Len    int                 `xml:"len,attr"`
					Times  []automationTimeXML `xml:"time"`
					Object struct {
						ID int `xml:"id,attr"`
					} `xml:"object"`
				} `xml:"automationpattern"`
			} `xml:"track"`
		} `xml:"trackcontainer"`
	} `xml:"song"`
}

func parseAutomationProject(t *testing.T, text string) automationProjectXML {
	t.Helper()
	var project automationProjectXML
	if err := xml.Unmarshal([]byte(text), &project); err != nil {
		t.Fatalf("Unmarshal() error = %v\n%s", err, text)
	}
	return project
}

func findAutomationTrackXML(t *testing.T, project automationProjectXML, name string) struct {
	Type            string `xml:"type,attr"`
	Name            string `xml:"name,attr"`
	InstrumentTrack struct {
		Pan        automationModelXML `xml:"pan"`
		Instrument struct {
			AudioFileProcessor struct {
				Amp automationModelXML `xml:"amp"`
			} `xml:"audiofileprocessor"`
		} `xml:"instrument"`
	} `xml:"instrumenttrack"`
	Pattern struct {
		Notes []noteXML `xml:"note"`
	} `xml:"pattern"`
	AutomationPattern struct {
		Name   string              `xml:"name,attr"`
		Prog   int                 `xml:"prog,attr"`
		Len    int                 `xml:"len,attr"`
		Times  []automationTimeXML `xml:"time"`
		Object struct {
			ID int `xml:"id,attr"`
		} `xml:"object"`
	} `xml:"automationpattern"`
} {
	t.Helper()
	return project.Song.TrackContainer.Tracks[0]
}

func automationPlan() *tracker.Plan {
	plan := noteTestPlan(32, tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Volume: 32, SampleVolume: 32, Duration: 12,
	})
	plan.Automation = []tracker.TrackAutomation{{
		Channel: 0, Sample: 1,
		Amp: []tracker.AutomationPoint{
			{Tick: 0, Value: 100, Prog: 1},
			{Tick: 12, Value: 96, Prog: 1},
		},
	}}
	return plan
}

func panPlan() *tracker.Plan {
	plan := noteTestPlan(64, tracker.Event{
		Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
		Key: 57, Pan: 30, Volume: 64, SampleVolume: 64, Duration: 12,
	})
	plan.Automation = []tracker.TrackAutomation{{
		Channel: 0, Sample: 1,
		Pan: []tracker.AutomationPoint{{Tick: 0, Value: -50, Prog: 0}},
	}}
	return plan
}

func TestAmpChildAndObjectID(t *testing.T) {
	project := parseAutomationProject(t, exportNoteTestXML(t, automationPlan()))
	var channel, auto *struct {
		Type            string `xml:"type,attr"`
		Name            string `xml:"name,attr"`
		InstrumentTrack struct {
			Pan        automationModelXML `xml:"pan"`
			Instrument struct {
				AudioFileProcessor struct {
					Amp automationModelXML `xml:"amp"`
				} `xml:"audiofileprocessor"`
			} `xml:"instrument"`
		} `xml:"instrumenttrack"`
		Pattern struct {
			Notes []noteXML `xml:"note"`
		} `xml:"pattern"`
		AutomationPattern struct {
			Name   string              `xml:"name,attr"`
			Prog   int                 `xml:"prog,attr"`
			Len    int                 `xml:"len,attr"`
			Times  []automationTimeXML `xml:"time"`
			Object struct {
				ID int `xml:"id,attr"`
			} `xml:"object"`
		} `xml:"automationpattern"`
	}
	for i := range project.Song.TrackContainer.Tracks {
		track := &project.Song.TrackContainer.Tracks[i]
		switch track.Name {
		case "Channel 1":
			channel = track
		case "AUTO Channel 1 · amp":
			auto = track
		}
	}
	if channel == nil || auto == nil {
		t.Fatalf("tracks = %+v, want Channel 1 and AUTO Channel 1 · amp", project.Song.TrackContainer.Tracks)
	}
	amp := channel.InstrumentTrack.Instrument.AudioFileProcessor.Amp
	if amp.ID != 1000 || amp.Value != 100 || amp.ScaleType != "linear" {
		t.Fatalf("amp model = %+v, want id 1000 value 100 linear", amp)
	}
	if auto.AutomationPattern.Name != "amp" || auto.AutomationPattern.Prog != 1 ||
		auto.AutomationPattern.Object.ID != 1000 || auto.AutomationPattern.Len != 192 {
		t.Fatalf("amp automation = %+v, want name amp prog 1 id 1000 len 192", auto.AutomationPattern)
	}
	if len(auto.AutomationPattern.Times) != 2 ||
		auto.AutomationPattern.Times[0] != (automationTimeXML{Pos: 0, Value: 100}) ||
		auto.AutomationPattern.Times[1] != (automationTimeXML{Pos: 12, Value: 96}) {
		t.Fatalf("amp times = %+v, want 0/100 and 12/96", auto.AutomationPattern.Times)
	}
	if len(channel.Pattern.Notes) == 0 || channel.Pattern.Notes[0].Vol != 50 {
		t.Fatalf("channel notes = %+v, want sample-only vol 50 with amp automation", channel.Pattern.Notes)
	}
}

func TestPanChildAndObjectID(t *testing.T) {
	project := parseAutomationProject(t, exportNoteTestXML(t, panPlan()))
	var channel, auto *struct {
		Type            string `xml:"type,attr"`
		Name            string `xml:"name,attr"`
		InstrumentTrack struct {
			Pan        automationModelXML `xml:"pan"`
			Instrument struct {
				AudioFileProcessor struct {
					Amp automationModelXML `xml:"amp"`
				} `xml:"audiofileprocessor"`
			} `xml:"instrument"`
		} `xml:"instrumenttrack"`
		Pattern struct {
			Notes []noteXML `xml:"note"`
		} `xml:"pattern"`
		AutomationPattern struct {
			Name   string              `xml:"name,attr"`
			Prog   int                 `xml:"prog,attr"`
			Len    int                 `xml:"len,attr"`
			Times  []automationTimeXML `xml:"time"`
			Object struct {
				ID int `xml:"id,attr"`
			} `xml:"object"`
		} `xml:"automationpattern"`
	}
	for i := range project.Song.TrackContainer.Tracks {
		track := &project.Song.TrackContainer.Tracks[i]
		switch track.Name {
		case "Channel 1":
			channel = track
		case "AUTO Channel 1 · pan":
			auto = track
		}
	}
	if channel == nil || auto == nil {
		t.Fatalf("tracks = %+v, want Channel 1 and AUTO Channel 1 · pan", project.Song.TrackContainer.Tracks)
	}
	pan := channel.InstrumentTrack.Pan
	if pan.ID != 1000 || pan.Value != -50 || pan.ScaleType != "linear" {
		t.Fatalf("pan model = %+v, want id 1000 value -50 linear", pan)
	}
	if auto.AutomationPattern.Name != "pan" || auto.AutomationPattern.Prog != 0 || auto.AutomationPattern.Object.ID != 1000 {
		t.Fatalf("pan automation = %+v, want name pan prog 0 id 1000", auto.AutomationPattern)
	}
	for _, note := range channel.Pattern.Notes {
		if note.Vol > 0 && note.Pan != 0 {
			t.Fatalf("note pan = %d, want 0 with pan automation", note.Pan)
		}
	}
}

func TestIDRange(t *testing.T) {
	plan := automationPlan()
	tracks, _ := buildTracks(plan)
	layout := buildAutomationLayout(plan, tracks)
	for _, spec := range layout {
		for _, id := range []int{spec.AmpID, spec.PanID} {
			if id == 0 {
				continue
			}
			if id < firstAutomationID || id > lastAutomationID {
				t.Fatalf("id %d outside %d..%d", id, firstAutomationID, lastAutomationID)
			}
		}
	}
}

func TestIDsUnique(t *testing.T) {
	samples := make([]tracker.Sample, 3)
	samples[1] = tracker.Sample{Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64}
	samples[2] = tracker.Sample{Index: 2, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64}
	plan := &tracker.Plan{
		Project: &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs: []tracker.Pair{
			{Channel: 0, Sample: 1},
			{Channel: 0, Sample: 2},
		},
		Channels: []tracker.ChannelPlan{{
			Index: 0,
			Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
				{Kind: tracker.EventNoteOn, Tick: 24, Channel: 0, Sample: 2, Key: 60, Volume: 64, SampleVolume: 64, Duration: 12},
			},
		}},
		Automation: []tracker.TrackAutomation{
			{Channel: 0, Sample: 1, Amp: []tracker.AutomationPoint{{Tick: 0, Value: 100, Prog: 0}}},
			{Channel: 0, Sample: 2, Amp: []tracker.AutomationPoint{{Tick: 0, Value: 50, Prog: 0}}},
		},
		TotalTicks: 192,
	}
	tracks, _ := buildTracks(plan)
	layout := buildAutomationLayout(plan, tracks)
	seen := map[int]bool{}
	for _, spec := range layout {
		for _, id := range []int{spec.AmpID, spec.PanID} {
			if id == 0 {
				continue
			}
			if seen[id] {
				t.Fatalf("duplicate id %d", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != 2 {
		t.Fatalf("ids = %v, want two unique ids", seen)
	}
}

func TestAmpAllocatedBeforePan(t *testing.T) {
	plan := automationPlan()
	plan.Automation[0].Pan = []tracker.AutomationPoint{{Tick: 0, Value: 25, Prog: 0}}
	tracks, _ := buildTracks(plan)
	layout := buildAutomationLayout(plan, tracks)
	spec := layout[automationKey(0, 1, 0, false, 0)]
	if spec.AmpID != 1000 || spec.PanID != 1001 {
		t.Fatalf("ids = amp %d pan %d, want amp 1000 pan 1001", spec.AmpID, spec.PanID)
	}
}

func TestAutomationTrackPlacement(t *testing.T) {
	plan := automationPlan()
	plan.Automation[0].Pan = []tracker.AutomationPoint{{Tick: 0, Value: 25, Prog: 0}}
	plan.Tempo = []tracker.TempoPoint{
		{Tick: 0, BPM: 125, BPMLmms: 125},
		{Tick: 192, BPM: 150, BPMLmms: 150},
	}
	plan.TotalTicks = 192
	project := parseAutomationProject(t, exportNoteTestXML(t, plan))
	var names []string
	for _, track := range project.Song.TrackContainer.Tracks {
		names = append(names, track.Name)
	}
	want := []string{"Channel 1", "AUTO Channel 1 · amp", "AUTO Channel 1 · pan", "AUTO Tempo"}
	if len(names) != len(want) {
		t.Fatalf("tracks = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("track[%d] = %q, want %q (order %v)", i, names[i], want[i], names)
		}
	}
	channel := project.Song.TrackContainer.Tracks[0]
	if channel.InstrumentTrack.Pan.ID != 1001 {
		t.Fatalf("pan model id = %d, want 1001", channel.InstrumentTrack.Pan.ID)
	}
	if channel.InstrumentTrack.Instrument.AudioFileProcessor.Amp.ID != 1000 {
		t.Fatalf("amp model id = %d, want 1000", channel.InstrumentTrack.Instrument.AudioFileProcessor.Amp.ID)
	}
}

func TestIDExhaustion(t *testing.T) {
	plan := &tracker.Plan{TotalTicks: 192}
	tracks := make([]trackSpec, 0, 1001)
	for i := 0; i < 1001; i++ {
		tracks = append(tracks, trackSpec{Channel: i, Sample: 1})
		plan.Automation = append(plan.Automation, tracker.TrackAutomation{
			Channel: i, Sample: 1,
			Amp: []tracker.AutomationPoint{{Tick: 0, Value: 100, Prog: 0}},
		})
	}
	if _, err := buildAutomationLayoutChecked(plan, tracks); !errors.Is(err, ErrAutomationIDExhausted) {
		t.Fatalf("buildAutomationLayoutChecked() error = %v, want ErrAutomationIDExhausted", err)
	}
	if !strings.Contains(ErrAutomationIDExhausted.Error(), "E_AUTOMATION_ID_EXHAUSTED") {
		t.Fatalf("error = %q, want code E_AUTOMATION_ID_EXHAUSTED", ErrAutomationIDExhausted.Error())
	}
}
