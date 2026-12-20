package lmms

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func layoutPlan() *tracker.Plan {
	samples := make([]tracker.Sample, 3)
	samples[1] = tracker.Sample{
		Index: 1, Name: "bass", Length: 2, PCM: []byte{0, 1}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
	}
	samples[2] = tracker.Sample{
		Index: 2, Name: "snare", Length: 2, PCM: []byte{2, 3}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
	}
	return &tracker.Plan{
		Project: &tracker.Project{Channels: 4, Samples: samples},
		UsedPairs: []tracker.Pair{
			{Channel: 2, Sample: 2},
			{Channel: 1, Sample: 2},
			{Channel: 1, Sample: 1},
			{Channel: 0, Sample: 1},
		},
		Channels: []tracker.ChannelPlan{
			{Index: 0, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
			{Index: 1, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 1, Sample: 2, Key: 62, Volume: 64, SampleVolume: 64, Duration: 12},
				{Kind: tracker.EventNoteOn, Tick: 12, Channel: 1, Sample: 1, Key: 60, Volume: 64, SampleVolume: 64, Duration: 12},
				{Kind: tracker.EventNoteOn, Tick: 24, Channel: 1, Sample: 2, Key: 64, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
			{Index: 2, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 2, Sample: 2, Key: 65, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
			{Index: 3, Events: nil},
		},
		TotalTicks: 192,
	}
}

func TestTrackOrderByChannelSample(t *testing.T) {
	plan := layoutPlan()
	tracks, diagnostics := buildTracks(plan)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnostics)
	}
	if len(tracks) != 4 {
		t.Fatalf("tracks = %d, want 4", len(tracks))
	}
	want := []struct {
		channel int
		sample  int
		name    string
	}{
		{channel: 0, sample: 1, name: "Channel 1"},
		{channel: 1, sample: 1, name: "Channel 2 · S01"},
		{channel: 1, sample: 2, name: "Channel 2 · S02"},
		{channel: 2, sample: 2, name: "Channel 3"},
	}
	for i, expected := range want {
		track := tracks[i]
		if track.Channel != expected.channel || track.Sample != expected.sample || track.Name != expected.name {
			t.Fatalf("track[%d] = channel %d sample %d name %q, want channel %d sample %d name %q",
				i, track.Channel, track.Sample, track.Name, expected.channel, expected.sample, expected.name)
		}
	}

	xml := exportTestTrack(t, plan, 1)
	var last int
	for _, name := range []string{
		`name="Channel 1"`,
		`name="Channel 2 · S01"`,
		`name="Channel 2 · S02"`,
		`name="Channel 3"`,
	} {
		index := strings.Index(xml, name)
		if index < 0 {
			t.Fatalf("XML missing %q\n%s", name, xml)
		}
		if index < last {
			t.Fatalf("XML track order out of sequence at %q\n%s", name, xml)
		}
		last = index
	}
}

func TestSingleSampleTrackName(t *testing.T) {
	plan := layoutPlan()
	tracks, _ := buildTracks(plan)
	for _, track := range tracks {
		switch track.Channel {
		case 0:
			if track.Name != "Channel 1" {
				t.Fatalf("channel 0 track name = %q, want %q", track.Name, "Channel 1")
			}
		case 2:
			if track.Name != "Channel 3" {
				t.Fatalf("channel 2 track name = %q, want %q", track.Name, "Channel 3")
			}
		}
	}
}

func variantLayoutPlan() *tracker.Plan {
	pcm := make([]byte, 512)
	for i := range pcm {
		pcm[i] = byte(i)
	}
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, Name: "drum", Length: 512, PCM: pcm,
		BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
		LoopStart: 0, LoopLength: 512, LoopEnabled: true,
	}
	variant := samples[1]
	variant.PCM = append([]byte(nil), pcm[256:]...)
	variant.Length = 256
	variant.LoopEnabled = false
	variant.LoopLength = 0
	return &tracker.Plan{
		Project: &tracker.Project{Channels: 2, Samples: samples},
		UsedPairs: []tracker.Pair{
			{Channel: 0, Sample: 1, Offset: 0},
			{Channel: 0, Sample: 1, Offset: 256},
			{Channel: 1, Sample: 1, Offset: 256},
		},
		Variants: []tracker.SampleVariant{
			{Channel: 0, Sample: 1, Offset: 256, Data: variant},
		},
		Channels: []tracker.ChannelPlan{
			{Index: 0, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: 1, Offset: 0, Key: 57, Volume: 64, SampleVolume: 64, Duration: 12},
				{Kind: tracker.EventNoteOn, Tick: 12, Channel: 0, Sample: 1, Offset: 256, Key: 60, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
			{Index: 1, Events: []tracker.Event{
				{Kind: tracker.EventNoteOn, Tick: 0, Channel: 1, Sample: 1, Offset: 256, Key: 62, Volume: 64, SampleVolume: 64, Duration: 12},
			}},
		},
		TotalTicks: 192,
	}
}

func TestOffsetVariantTrackAndWAVNames(t *testing.T) {
	plan := variantLayoutPlan()
	instruments, diagnostics := buildInstruments(plan)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	if len(instruments) != 2 || instruments[0].Name != "S01" || instruments[1].Name != "S01 @256" {
		t.Fatalf("instruments = %+v, want S01 and S01 @256", instruments)
	}
	tracks, diagnostics := buildTracks(plan)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	wantNames := []string{"Channel 1 · S01", "Channel 1 · S01 @256", "Channel 2"}
	if len(tracks) != len(wantNames) {
		t.Fatalf("tracks = %d, want %d", len(tracks), len(wantNames))
	}
	for i, name := range wantNames {
		if tracks[i].Name != name {
			t.Fatalf("track[%d] = %q, want %q", i, tracks[i].Name, name)
		}
	}
	if tracks[0].Data == nil || tracks[0].Data.Length != 512 ||
		tracks[1].Data == nil || tracks[1].Data.Length != 256 ||
		tracks[2].Data == nil || tracks[2].Data.Length != 256 {
		t.Fatalf("track data lengths = %v/%v/%v, want 512/256/256", tracks[0].Data, tracks[1].Data, tracks[2].Data)
	}

	dir := t.TempDir()
	sampleDir := filepath.Join(dir, "samples")
	output := filepath.Join(dir, "offsets.mmp")
	if err := Export(plan, ExportOptions{
		OutputPath: output,
		SampleDir:  sampleDir,
		SourceName: "offsets",
		Interp:     1,
	}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	baseWav := filepath.Join(sampleDir, "offsets_S01.wav")
	variantWav := filepath.Join(sampleDir, "offsets_S01_@256.wav")
	baseInfo, err := os.Stat(baseWav)
	if err != nil {
		t.Fatalf("Stat(base WAV) error = %v", err)
	}
	variantInfo, err := os.Stat(variantWav)
	if err != nil {
		t.Fatalf("Stat(variant WAV) error = %v", err)
	}
	if baseInfo.Size() <= variantInfo.Size() {
		t.Fatalf("WAV sizes = base %d variant %d, want variant shorter", baseInfo.Size(), variantInfo.Size())
	}
	projectData, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(projectData)
	absVariant, err := filepath.Abs(variantWav)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	for _, part := range []string{
		`name="Channel 1 · S01"`,
		`name="Channel 1 · S01 @256"`,
		`name="Channel 2"`,
		`src="` + absVariant + `"`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}

func TestMultiSampleTrackName(t *testing.T) {
	plan := layoutPlan()
	tracks, _ := buildTracks(plan)
	var names []string
	for _, track := range tracks {
		if track.Channel == 1 {
			names = append(names, track.Name)
		}
	}
	if len(names) != 2 || names[0] != "Channel 2 · S01" || names[1] != "Channel 2 · S02" {
		t.Fatalf("channel 1 track names = %v, want [Channel 2 · S01 Channel 2 · S02]", names)
	}
	xml := exportTestTrack(t, plan, 1)
	if strings.Count(xml, "<track type=\"0\"") != 4 {
		t.Fatalf("instrument track count = %d, want 4", strings.Count(xml, "<track type=\"0\""))
	}
	if !strings.Contains(xml, `<pattern type="1" name="Channel 2 · S01" pos="0" muted="0" steps="16">`) {
		t.Fatalf("XML missing multi-sample pattern name\n%s", xml)
	}
}

func TestFilterMutationWAVNames(t *testing.T) {
	opts := ExportOptions{SourceName: "song", SampleDir: "samples"}
	tests := []struct {
		name  string
		track trackSpec
		want  string
	}{
		{
			name:  "base",
			track: trackSpec{Sample: 1},
			want:  filepath.Join("samples", "song_S01.wav"),
		},
		{
			name:  "offset",
			track: trackSpec{Sample: 1, Offset: 512},
			want:  filepath.Join("samples", "song_S01_@512.wav"),
		},
		{
			name:  "filtered",
			track: trackSpec{Sample: 1, Filtered: true},
			want:  filepath.Join("samples", "song_S01_LPF.wav"),
		},
		{
			name:  "offset filtered",
			track: trackSpec{Sample: 1, Offset: 512, Filtered: true},
			want:  filepath.Join("samples", "song_S01_@512_LPF.wav"),
		},
		{
			name:  "mutation",
			track: trackSpec{Sample: 1, Mutation: 3},
			want:  filepath.Join("samples", "song_S01_EF003.wav"),
		},
		{
			name:  "offset filtered mutation",
			track: trackSpec{Sample: 1, Offset: 512, Filtered: true, Mutation: 3},
			want:  filepath.Join("samples", "song_S01_@512_LPF_EF003.wav"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := externalWAVPath(opts, tt.track); got != tt.want {
				t.Fatalf("externalWAVPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func variantTrackPlan() *tracker.Plan {
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, Name: "bass", Length: 2, PCM: []byte{0, 1},
		BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
	}
	variant := samples[1]
	keys := []variantKey{
		{Sample: 1, Offset: 0, Filtered: false, Mutation: 0},
		{Sample: 1, Offset: 0, Filtered: false, Mutation: 3},
		{Sample: 1, Offset: 0, Filtered: true, Mutation: 0},
		{Sample: 1, Offset: 512, Filtered: false, Mutation: 0},
		{Sample: 1, Offset: 512, Filtered: true, Mutation: 0},
		{Sample: 1, Offset: 512, Filtered: true, Mutation: 3},
	}
	unsorted := []variantKey{keys[5], keys[3], keys[1], keys[4], keys[0], keys[2]}
	plan := &tracker.Plan{Project: &tracker.Project{Channels: 1, Samples: samples}}
	for _, key := range unsorted {
		pair := tracker.Pair{
			Channel: 0, Sample: key.Sample, Offset: key.Offset,
			Filtered: key.Filtered, Mutation: key.Mutation,
		}
		plan.UsedPairs = append(plan.UsedPairs, pair)
		if key.Filtered || key.Mutation > 0 {
			plan.Variants = append(plan.Variants, tracker.SampleVariant{
				Channel: 0, Sample: key.Sample, Offset: key.Offset,
				Filtered: key.Filtered, Mutation: key.Mutation, Data: variant,
			})
		}
		plan.Channels = append(plan.Channels, tracker.ChannelPlan{
			Index: 0,
			Events: []tracker.Event{{
				Kind: tracker.EventNoteOn, Tick: 0, Channel: 0, Sample: key.Sample,
				Offset: key.Offset, Filtered: key.Filtered, Mutation: key.Mutation,
				Key: 57, Volume: 64, SampleVolume: 64, Duration: 12,
			}},
		})
	}
	return plan
}

func TestVariantKeySorting(t *testing.T) {
	plan := variantTrackPlan()
	instruments, diagnostics := buildInstruments(plan)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	wantInstruments := []string{"S01", "S01 EF003", "S01 LPF", "S01 @512", "S01 @512 LPF", "S01 @512 LPF EF003"}
	if len(instruments) != len(wantInstruments) {
		t.Fatalf("instruments = %+v, want %d", instruments, len(wantInstruments))
	}
	for i, want := range wantInstruments {
		if instruments[i].Name != want {
			t.Fatalf("instrument[%d] = %q, want %q", i, instruments[i].Name, want)
		}
	}

	tracks, diagnostics := buildTracks(plan)
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want none", diagnostics)
	}
	wantTracks := []string{
		"Channel 1 · S01",
		"Channel 1 · S01 EF003",
		"Channel 1 · S01 LPF",
		"Channel 1 · S01 @512",
		"Channel 1 · S01 @512 LPF",
		"Channel 1 · S01 @512 LPF EF003",
	}
	if len(tracks) != len(wantTracks) {
		t.Fatalf("tracks = %+v, want %d", tracks, len(wantTracks))
	}
	for i, want := range wantTracks {
		if tracks[i].Name != want {
			t.Fatalf("track[%d] = %q, want %q", i, tracks[i].Name, want)
		}
	}
}
