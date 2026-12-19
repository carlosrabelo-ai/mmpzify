package lmms

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func skeletonPlan(channels int, bpm float64) *tracker.Plan {
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, Length: 1, PCM: []byte{0}, BitDepth: 8, Channels: 1, Rate: 44100, Volume: 64,
	}
	plan := &tracker.Plan{
		Project: &tracker.Project{Channels: channels, Samples: samples},
		Tempo:   []tracker.TempoPoint{{Tick: 0, BPM: 125, Speed: 6, BPMLmms: bpm}},
	}
	for channel := 0; channel < channels; channel++ {
		plan.UsedPairs = append(plan.UsedPairs, tracker.Pair{Channel: channel, Sample: 1})
		plan.Channels = append(plan.Channels, tracker.ChannelPlan{
			Index: channel,
			Events: []tracker.Event{{
				Kind: tracker.EventNoteOn, Tick: 0, Channel: channel, Sample: 1,
				Key: 57, Volume: 64, SampleVolume: 64, Duration: 12,
			}},
		})
	}
	return plan
}

func exportToTemp(t *testing.T, plan *tracker.Plan, opts ExportOptions) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "song.mmp")
	opts.OutputPath = path
	if err := Export(plan, opts); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	return path
}

func readOutput(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	return string(data)
}

func TestRootAndHead(t *testing.T) {
	path := exportToTemp(t, skeletonPlan(1, 125), ExportOptions{Interp: 1})
	got := readOutput(t, path)
	prefix := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<!DOCTYPE lmms-project>` + "\n" +
		`<lmms-project creator="mmpzify" creatorversion="1.2.2" version="1.0" type="song">` +
		`<head bpm="125" timesig_numerator="4" timesig_denominator="4" mastervol="100" masterpitch="0"/>`
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("output prefix = %q, want %q", got, prefix)
	}
}

func TestHeadBPMFormatting(t *testing.T) {
	tests := []struct {
		name string
		plan *tracker.Plan
		want string
	}{
		{name: "fractional", plan: skeletonPlan(0, 140.5), want: `<head bpm="140.5"`},
		{name: "integer trimmed", plan: skeletonPlan(0, 150), want: `<head bpm="150"`},
		{name: "no tempo", plan: &tracker.Plan{Project: &tracker.Project{}}, want: `<head bpm="125"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := exportToTemp(t, tt.plan, ExportOptions{Interp: 1})
			if got := readOutput(t, path); !strings.Contains(got, tt.want) {
				t.Fatalf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestChannelPlaceholderTracks(t *testing.T) {
	path := exportToTemp(t, skeletonPlan(2, 125), ExportOptions{Interp: 1})
	got := readOutput(t, path)

	for _, part := range []string{
		`<trackcontainer type="song">`,
		`<track type="0" name="Channel 1" solo="0" muted="0">`,
		`<track type="0" name="Channel 2" solo="0" muted="0">`,
		`<instrumenttrack vol="100" pan="0" pitch="0" pitchrange="1" basenote="57" usemasterpitch="1">`,
		`<instrument name="audiofileprocessor">`,
		`<audiofileprocessor src="`,
		` reversed="0" looped="0" amp="100" sframe="0" eframe="1" lframe="0" stutter="0" interp="1"/>`,
		`<pattern type="1" name="Channel 1" pos="0" muted="0" steps="16">`,
		`<pattern type="1" name="Channel 2" pos="0" muted="0" steps="16">`,
		`<note key="57" vol="100" pan="0" len="12" pos="0"/>`,
		`</trackcontainer></song></lmms-project>`,
	} {
		if !strings.Contains(got, part) {
			t.Fatalf("output missing %q:\n%s", part, got)
		}
	}
	if strings.Index(got, `name="Channel 1"`) > strings.Index(got, `name="Channel 2"`) {
		t.Fatalf("tracks not ordered Channel 1 before Channel 2:\n%s", got)
	}
	if strings.Count(got, `<track type="0"`) != 2 {
		t.Fatalf("track count = %d, want 2", strings.Count(got, `<track type="0"`))
	}
	if strings.Count(got, `<note `) != 2 {
		t.Fatalf("note count = %d, want 2:\n%s", strings.Count(got, `<note `), got)
	}
}

func TestSkeletonDeterminism(t *testing.T) {
	plan := skeletonPlan(2, 125)
	dir := t.TempDir()
	sampleDir := filepath.Join(dir, "samples")
	firstPath := filepath.Join(dir, "first.mmp")
	secondPath := filepath.Join(dir, "second.mmp")
	for _, path := range []string{firstPath, secondPath} {
		if err := Export(plan, ExportOptions{
			OutputPath: path, SampleDir: sampleDir, SourceName: "song", Interp: 1, Overwrite: true,
		}); err != nil {
			t.Fatalf("Export() error = %v", err)
		}
	}
	if first := readOutput(t, firstPath); first != readOutput(t, secondPath) {
		t.Fatalf("outputs differ")
	}
}

func TestSchema12InterpAttribute(t *testing.T) {
	for _, interp := range []int{0, 1, 2} {
		path := exportToTemp(t, skeletonPlan(1, 125), ExportOptions{Interp: interp})
		want := `interp="` + string(rune('0'+interp)) + `"`
		if got := readOutput(t, path); !strings.Contains(got, want) {
			t.Fatalf("interp %d: output missing %q:\n%s", interp, want, got)
		}
	}
}
