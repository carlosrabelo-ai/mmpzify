package cli

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/lmms"
	"github.com/carlosrabelo/mmpzify/mmpzify/internal/tracker"
)

func writeSampleFixture(t *testing.T, dir string) string {
	t.Helper()
	input := filepath.Join(dir, "one_sample.mod")
	if err := os.WriteFile(input, readFixture(t), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return input
}

func TestExternalWAVFilesExist(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)
	output := filepath.Join(dir, "song.mmp")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	wavPath := filepath.Join(dir, "song.samples", "one_sample_S01.wav")
	data, err := os.ReadFile(wavPath)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", wavPath, err)
	}
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		t.Fatalf("not a RIFF/WAVE file: %q", data[:minTest(len(data), 12)])
	}
	projectData, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	absWav, err := filepath.Abs(wavPath)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	if !strings.Contains(string(projectData), `src="`+absWav+`"`) {
		t.Fatalf("XML missing absolute src %q", absWav)
	}
}

func TestDefaultSampleDir(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	sampleDir := filepath.Join(dir, "one_sample")
	if _, err := os.Stat(filepath.Join(sampleDir, "one_sample_S01.wav")); err != nil {
		t.Fatalf("default sample WAV missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "one_sample.mmp")); err != nil {
		t.Fatalf("default project missing: %v", err)
	}
	if want := "instruments: 1 external -> " + sampleDir + "\n"; !strings.Contains(stdout.String(), want) {
		t.Fatalf("stdout = %q, want line %q", stdout.String(), want)
	}
}

func TestSampleDirOption(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)
	output := filepath.Join(dir, "song.mmp")
	sampleDir := filepath.Join(dir, "custom-samples")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--sample-dir", sampleDir}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "one_sample_S01.wav")); err != nil {
		t.Fatalf("custom sample WAV missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "song.samples")); !os.IsNotExist(err) {
		t.Fatalf("default sample dir should not be created when --sample-dir is set: %v", err)
	}
	if want := "instruments: 1 external -> " + sampleDir + "\n"; !strings.Contains(stdout.String(), want) {
		t.Fatalf("stdout = %q, want line %q", stdout.String(), want)
	}
}

func TestConvertInstrumentSummary(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)
	output := filepath.Join(dir, "out.mmp")
	sampleDir := filepath.Join(dir, "out.samples")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	want := "convert: wrote " + output + " (" + itoaTest(int(info.Size())) + " bytes, schema 1.2)\n" +
		"instruments: 1 external -> " + sampleDir + "\n" +
		"instrument tracks: 1\n" +
		"sample variants: 0 (limit 64)\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestWAVRateOption(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)
	output := filepath.Join(dir, "out.mmp")
	sampleDir := filepath.Join(dir, "out.samples")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--wav-rate", "22050"}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(sampleDir, "one_sample_S01.wav"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if len(data) < 44 {
		t.Fatalf("WAV too short: %d", len(data))
	}
	if rate := binary.LittleEndian.Uint32(data[24:28]); rate != 22050 {
		t.Fatalf("rate = %d, want 22050", rate)
	}
	if byteRate := binary.LittleEndian.Uint32(data[28:32]); byteRate != 22050*2 {
		t.Fatalf("byte rate = %d, want %d", byteRate, 22050*2)
	}

	outputDefault := filepath.Join(dir, "default.mmp")
	sampleDirDefault := filepath.Join(dir, "default.samples")
	if code := runConvert([]string{input, "--output", outputDefault, "--sample-dir", sampleDirDefault}, &stdout, &stderr); code != 0 {
		t.Fatalf("default runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	defaultData, err := os.ReadFile(filepath.Join(sampleDirDefault, "one_sample_S01.wav"))
	if err != nil {
		t.Fatalf("ReadFile(default) error = %v", err)
	}
	if rate := binary.LittleEndian.Uint32(defaultData[24:28]); rate != 8287 {
		t.Fatalf("default rate = %d, want 8287", rate)
	}
}

func TestOverwriteWAVFiles(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)
	output := filepath.Join(dir, "first.mmp")
	sampleDir := filepath.Join(dir, "shared-samples")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output, "--sample-dir", sampleDir}, &stdout, &stderr); code != 0 {
		t.Fatalf("first runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	wavPath := filepath.Join(sampleDir, "one_sample_S01.wav")
	sentinel := []byte("SENTINEL")
	if err := os.WriteFile(wavPath, sentinel, 0o644); err != nil {
		t.Fatalf("WriteFile(sentinel) error = %v", err)
	}

	secondOutput := filepath.Join(dir, "second.mmp")
	stdout.Reset()
	stderr.Reset()
	if code := runConvert([]string{input, "--output", secondOutput, "--sample-dir", sampleDir}, &stdout, &stderr); code != 5 {
		t.Fatalf("no-overwrite runConvert() = %d, want 5; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "E_OUTPUT_EXISTS") {
		t.Fatalf("stderr = %q, want E_OUTPUT_EXISTS", stderr.String())
	}
	if _, err := os.Stat(secondOutput); !os.IsNotExist(err) {
		t.Fatalf("output should not be written when WAV exists: %v", err)
	}
	if got, err := os.ReadFile(wavPath); err != nil || !bytes.Equal(got, sentinel) {
		t.Fatalf("WAV was modified on failed overwrite: %q, err=%v", got, err)
	}

	stdout.Reset()
	stderr.Reset()
	if code := runConvert([]string{input, "--output", secondOutput, "--sample-dir", sampleDir, "--overwrite"}, &stdout, &stderr); code != 0 {
		t.Fatalf("overwrite runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(secondOutput); err != nil {
		t.Fatalf("output missing after overwrite: %v", err)
	}
	got, err := os.ReadFile(wavPath)
	if err != nil {
		t.Fatalf("ReadFile(overwritten WAV) error = %v", err)
	}
	if len(got) < 4 || string(got[0:4]) != "RIFF" {
		t.Fatalf("WAV was not overwritten: %q", got[:minTest(len(got), 4)])
	}

	existingOutput := filepath.Join(dir, "existing.mmp")
	if err := os.WriteFile(existingOutput, []byte("old"), 0o644); err != nil {
		t.Fatalf("WriteFile(existing output) error = %v", err)
	}
	freshSamples := filepath.Join(dir, "fresh.samples")
	stdout.Reset()
	stderr.Reset()
	if code := runConvert([]string{input, "--output", existingOutput, "--sample-dir", freshSamples}, &stdout, &stderr); code != 5 {
		t.Fatalf("existing-output runConvert() = %d, want 5; stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(freshSamples); !os.IsNotExist(err) {
		t.Fatalf("sample dir should not be created when output exists: %v", err)
	}
}

func TestWAVWrittenOncePerVariant(t *testing.T) {
	dir := t.TempDir()
	sampleDir := filepath.Join(dir, "samples")
	output := filepath.Join(dir, "song.mmp")
	samples := make([]tracker.Sample, 2)
	samples[1] = tracker.Sample{
		Index: 1, Length: 2, PCM: []byte{0, 1}, BitDepth: 8, Channels: 1, Rate: 8287, Volume: 64,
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
	opts := lmms.ExportOptions{
		OutputPath: output, SampleDir: sampleDir, SourceName: "song", Interp: 1, Overwrite: true,
	}
	for i := 0; i < 2; i++ {
		if err := lmms.Export(plan, opts); err != nil {
			t.Fatalf("Export(%d) error = %v", i, err)
		}
		entries, err := os.ReadDir(sampleDir)
		if err != nil {
			t.Fatalf("ReadDir() error = %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "song_S01.wav" {
			t.Fatalf("sample files = %v, want only song_S01.wav", entries)
		}
	}
	projectData, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	if count := strings.Count(string(projectData), "song_S01.wav"); count != 2 {
		t.Fatalf("shared sample src references = %d, want 2", count)
	}
}

func TestSampleFlagsUsageErrors(t *testing.T) {
	dir := t.TempDir()
	input := writeSampleFixture(t, dir)
	tests := []struct {
		name   string
		args   []string
		output string
	}{
		{name: "missing sample dir", args: []string{input, "--sample-dir"}, output: "mmpzify: missing value for --sample-dir\n"},
		{name: "missing wav rate", args: []string{input, "--wav-rate"}, output: "mmpzify: missing value for --wav-rate\n"},
		{name: "negative wav rate", args: []string{input, "--wav-rate", "-1"}, output: "mmpzify: invalid value for --wav-rate: -1\n"},
		{name: "non numeric wav rate", args: []string{input, "--wav-rate", "fast"}, output: "mmpzify: invalid value for --wav-rate: fast\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runConvert(tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("runConvert() = %d, want 2; stderr = %q", code, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if stderr.String() != tt.output {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.output)
			}
		})
	}
}
