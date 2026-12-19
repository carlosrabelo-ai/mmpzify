package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	sampleDir := filepath.Join(dir, "one_sample.samples")
	if _, err := os.Stat(filepath.Join(sampleDir, "one_sample_S01.wav")); err != nil {
		t.Fatalf("default sample WAV missing: %v", err)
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
		"instrument tracks: 1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}
