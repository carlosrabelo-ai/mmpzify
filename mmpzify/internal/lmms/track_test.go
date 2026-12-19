package lmms

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/sequencer"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func testSamplePlan() *tracker.Plan {
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, PCM: []byte{0, 1, 2, 3}, Length: 4,
		BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
		LoopStart: 1, LoopLength: 3, LoopEnabled: true,
	}
	return &tracker.Plan{
		Project:   &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs: []tracker.Pair{{Channel: 0, Sample: 1}},
		Channels: []tracker.ChannelPlan{{
			Index: 0,
			Events: []tracker.Event{{
				Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
				Key: 57, Volume: 64, SampleVolume: 64, Duration: 12,
			}},
		}},
		TotalTicks: 192,
	}
}

func exportTestTrack(t *testing.T, plan *tracker.Plan, interp int) string {
	t.Helper()
	dir := t.TempDir()
	output := filepath.Join(dir, "song.mmp")
	if err := Export(plan, ExportOptions{
		OutputPath: output,
		SampleDir:  filepath.Join(dir, "samples"),
		SourceName: "song",
		Interp:     interp,
	}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	return string(data)
}

func TestAFPAttributes(t *testing.T) {
	dir := t.TempDir()
	plan := testSamplePlan()
	output := filepath.Join(dir, "song.mmp")
	sampleDir := filepath.Join(dir, "samples")
	if err := Export(plan, ExportOptions{
		OutputPath: output,
		SampleDir:  sampleDir,
		SourceName: "song",
		Interp:     1,
	}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	xml := string(data)
	wantSrc := filepath.Join(sampleDir, "song_S01.wav")
	absSrc, err := filepath.Abs(wantSrc)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	checks := []string{
		`<instrumenttrack vol="100" pan="0" pitch="0" pitchrange="1" basenote="57" usemasterpitch="1">`,
		`<audiofileprocessor src="` + absSrc + `"`,
		`reversed="0" looped="1" amp="100" sframe="0" eframe="1" lframe="0.333333" stutter="0" interp="1"/>`,
	}
	for _, want := range checks {
		if !strings.Contains(xml, want) {
			t.Fatalf("XML missing %q\n%s", want, xml)
		}
	}
}

func TestInterpAttribute(t *testing.T) {
	for _, interp := range []int{0, 1, 2} {
		xml := exportTestTrack(t, testSamplePlan(), interp)
		want := `stutter="0" interp="` + string(rune('0'+interp)) + `"/>`
		if !strings.Contains(xml, want) {
			t.Fatalf("interp %d: XML missing %q", interp, want)
		}
	}
}

func TestAbsoluteSrcPath(t *testing.T) {
	opts := ExportOptions{SampleDir: "samples", SourceName: "song"}
	track := trackSpec{Sample: 1, Offset: 256}
	path := externalWAVPath(opts, track)
	if path != filepath.Join("samples", "song_S01_@256.wav") {
		t.Fatalf("externalWAVPath() = %q", path)
	}
	src := externalSource(opts, track)
	if !filepath.IsAbs(src) {
		t.Fatalf("externalSource() = %q, want absolute", src)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	if src != abs {
		t.Fatalf("externalSource() = %q, want %q", src, abs)
	}
}

func TestTrackNameSanitized(t *testing.T) {
	name := sanitizeTrackName("CH1\x01 · S01 " + strings.Repeat("x", 100))
	if utf8.RuneCountInString(name) > 64 {
		t.Fatalf("name length = %d, want <= 64", utf8.RuneCountInString(name))
	}
	if strings.ContainsRune(name, 0x01) {
		t.Fatalf("name contains control character: %q", name)
	}
	if !strings.HasPrefix(name, "CH1 · S01") {
		t.Fatalf("name = %q, want CH1 · S01 prefix", name)
	}
	if got := sanitizeTrackName("  a\t\tb  \x7f c  "); got != "a b c" {
		t.Fatalf("sanitizeTrackName() = %q, want %q", got, "a b c")
	}
}

func TestUnusedSamplesSkipped(t *testing.T) {
	samples := make([]tracker.Sample, 3)
	samples[1] = tracker.Sample{Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64}
	samples[2] = tracker.Sample{Index: 2, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64}
	plan := &tracker.Plan{
		Project:   &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs: []tracker.Pair{{Channel: 0, Sample: 1}},
		Channels: []tracker.ChannelPlan{{
			Index: 0,
			Events: []tracker.Event{{
				Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
				Key: 57, Volume: 64, SampleVolume: 64, Duration: 12,
			}},
		}},
		TotalTicks: 192,
	}
	tracks, diagnostics := buildTracks(plan)
	if len(tracks) != 1 {
		t.Fatalf("tracks = %d, want 1", len(tracks))
	}
	if tracks[0].Name != "Channel 1" {
		t.Fatalf("track name = %q, want Channel 1", tracks[0].Name)
	}
	instruments, _ := buildInstruments(plan)
	if len(instruments) != 1 || instruments[0].Sample != 1 {
		t.Fatalf("instruments = %+v, want only sample 1", instruments)
	}
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
}

func TestEmptySampleWarning(t *testing.T) {
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{Index: 1, Length: 0, BitDepth: 8, Channels: 1}
	plan := &tracker.Plan{
		Project:   &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs: []tracker.Pair{{Channel: 0, Sample: 1}},
		Channels: []tracker.ChannelPlan{{
			Index: 0,
			Events: []tracker.Event{{
				Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1,
				Key: 57, Volume: 64, SampleVolume: 64, Duration: 12,
			}},
		}},
		TotalTicks: 192,
	}
	tracks, diagnostics := buildTracks(plan)
	if len(tracks) != 0 {
		t.Fatalf("tracks = %d, want 0", len(tracks))
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "W_EMPTY_SAMPLE" || diagnostics[0].Severity != diag.Warning {
		t.Fatalf("diagnostics = %v, want one W_EMPTY_SAMPLE", diagnostics)
	}
}

func TestEmptySampleNotesSkipped(t *testing.T) {
	samples := make([]tracker.Sample, 3)
	samples[1] = tracker.Sample{
		Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
	}
	samples[2] = tracker.Sample{Index: 2, Length: 0, BitDepth: 8, Channels: 1}
	plan := &tracker.Plan{
		Project:   &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs: []tracker.Pair{{Channel: 0, Sample: 1}, {Channel: 0, Sample: 2}},
		Channels: []tracker.ChannelPlan{{
			Index: 0,
			Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 2, Key: 60, Volume: 64, SampleVolume: 64, Duration: 12},
				{Kind: tracker.EventNoteOn, Tick: 12, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
			},
		}},
		TotalTicks: 192,
	}
	tracks, trackDiagnostics := buildTracks(plan)
	noteDiagnostics, err := validateNoteTracks(plan, tracks)
	if err != nil {
		t.Fatalf("validateNoteTracks() error = %v", err)
	}
	diagnostics := append(trackDiagnostics, noteDiagnostics...)
	found := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "W_NOTE_EMPTY_SAMPLE" || diagnostic.Code == "W_EMPTY_SAMPLE" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("diagnostics = %v, want W_NOTE_EMPTY_SAMPLE or W_EMPTY_SAMPLE", diagnostics)
	}
	if len(tracks) != 1 || tracks[0].Sample != 1 || tracks[0].Name != "Channel 1" {
		t.Fatalf("tracks = %+v, want single non-empty sample track", tracks)
	}
}

func TestMissingTrackError(t *testing.T) {
	samples := make([]tracker.Sample, 3)
	samples[1] = tracker.Sample{Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64}
	samples[2] = tracker.Sample{Index: 2, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64}
	plan := &tracker.Plan{
		Project:   &tracker.Project{Channels: 1, Samples: samples},
		UsedPairs: []tracker.Pair{{Channel: 0, Sample: 1}},
		Channels: []tracker.ChannelPlan{{
			Index: 0,
			Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
				{Kind: tracker.EventNoteOn, Tick: 12, Channel: 0, Sample: 2, Key: 59, Volume: 64, SampleVolume: 64, Duration: 12},
			},
		}},
		TotalTicks: 192,
	}
	tracks, _ := buildTracks(plan)
	if _, err := validateNoteTracks(plan, tracks); !errors.Is(err, ErrTrackMissing) {
		t.Fatalf("validateNoteTracks() error = %v, want ErrTrackMissing", err)
	}
	output := filepath.Join(t.TempDir(), "missing.mmp")
	err := Export(plan, ExportOptions{OutputPath: output, SampleDir: filepath.Join(t.TempDir(), "samples"), SourceName: "missing", Interp: 1})
	if !errors.Is(err, ErrTrackMissing) {
		t.Fatalf("Export() error = %v, want ErrTrackMissing", err)
	}
}

func TestNoteGoesToPairTrack(t *testing.T) {
	samples := make([]tracker.Sample, 3)
	samples[1] = tracker.Sample{
		Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
	}
	samples[2] = tracker.Sample{
		Index: 2, Length: 1, PCM: []byte{1}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
	}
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
				{Kind: tracker.EventNoteOn, Tick: 24, Channel: 0, Sample: 2, Key: 59, Volume: 64, SampleVolume: 64, Duration: 12},
			},
		}},
		TotalTicks: 192,
	}
	text := exportNoteTestXML(t, plan)
	project := parseNoteProject(t, text)
	tracks := project.Song.TrackContainer.Tracks
	if len(tracks) != 2 {
		t.Fatalf("tracks = %d, want 2 pair tracks\n%s", len(tracks), text)
	}
	if tracks[0].Name != "Channel 1 · S01" || tracks[1].Name != "Channel 1 · S02" {
		t.Fatalf("track names = %q/%q, want Channel 1 · S01/S02", tracks[0].Name, tracks[1].Name)
	}
	firstNotes := soundingNotes(tracks[0].Pattern.Notes)
	secondNotes := soundingNotes(tracks[1].Pattern.Notes)
	if len(firstNotes) != 1 || firstNotes[0].Key != 57 {
		t.Fatalf("S01 notes = %+v, want single key 57", firstNotes)
	}
	if len(secondNotes) != 1 || secondNotes[0].Key != 59 || secondNotes[0].Pos != 24 {
		t.Fatalf("S02 notes = %+v, want single key 59 at pos 24", secondNotes)
	}
}

func TestMonophonicCut(t *testing.T) {
	project := &tracker.Project{
		Format:     tracker.FormatMOD,
		Channels:   1,
		SongLength: 1,
		Orders:     []int{0},
		Patterns: []tracker.Pattern{{
			Rows:  64,
			Cells: make([]tracker.Cell, 64),
		}},
		Samples: make([]tracker.Sample, 2),
	}
	project.Samples[1] = tracker.Sample{
		Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
	}
	project.Patterns[0].Cells[0] = tracker.Cell{Note: 428, Instrument: 1}
	project.Patterns[0].Cells[4] = tracker.Cell{Note: 428, Instrument: 1}
	plan, diagnostics := sequencer.Build(project, sequencer.Options{})
	if hasFatalDiagnostic(diagnostics) {
		t.Fatalf("Build() diagnostics = %v, want no error", diagnostics)
	}
	text := exportNoteTestXML(t, plan)
	notes := soundingNotes(parseNoteProject(t, text).Song.TrackContainer.Tracks[0].Pattern.Notes)
	if len(notes) != 2 {
		t.Fatalf("notes = %d, want 2\n%s", len(notes), text)
	}
	if notes[0].Pos+notes[0].Len > notes[1].Pos {
		t.Fatalf("notes overlap: %+v %+v", notes[0], notes[1])
	}
	if notes[0].Pos != 0 || notes[0].Len != 48 || notes[1].Pos != 48 {
		t.Fatalf("notes = %+v, want pos 0 len 48 and pos 48", notes)
	}
}

func hasFatalDiagnostic(diagnostics []diag.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == diag.Error {
			return true
		}
	}
	return false
}

func TestSharedInstrumentDedup(t *testing.T) {
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, Name: "bass", Length: 2, PCM: []byte{0, 1}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
	}
	plan := &tracker.Plan{
		Project: &tracker.Project{Channels: 2, Samples: samples},
		UsedPairs: []tracker.Pair{
			{Channel: 0, Sample: 1},
			{Channel: 1, Sample: 1},
		},
		Channels: []tracker.ChannelPlan{
			{Index: 0, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
			{Index: 1, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 1, Sample: 1, Key: 60, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
		},
		TotalTicks: 192,
	}
	instruments, diagnostics := buildInstruments(plan)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(instruments) != 1 || instruments[0].Name != "S01" {
		t.Fatalf("instruments = %+v, want one shared S01", instruments)
	}
	tracks, _ := buildTracks(plan)
	if len(tracks) != 2 {
		t.Fatalf("tracks = %d, want 2 channel tracks sharing S01", len(tracks))
	}
	xml := exportTestTrack(t, plan, 1)
	if strings.Count(xml, "song_S01.wav") != 2 {
		t.Fatalf("expected shared src referenced twice, got %d\n%s", strings.Count(xml, "song_S01.wav"), xml)
	}
}
