package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEmptySampleFixture(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", "empty_sample_note.mod"))
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	input := filepath.Join(dir, "empty_sample_note.mod")
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return input
}

func TestConvertEmptySampleNote(t *testing.T) {
	dir := t.TempDir()
	input := writeEmptySampleFixture(t, dir)
	output := filepath.Join(dir, "empty.mmp")
	sampleDir := filepath.Join(dir, "empty.samples")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "mmpzify: W_EMPTY_SAMPLE:") {
		t.Fatalf("stderr = %q, want W_EMPTY_SAMPLE", stderr.String())
	}
	if !strings.Contains(stderr.String(), "mmpzify: W_NOTE_EMPTY_SAMPLE:") {
		t.Fatalf("stderr = %q, want W_NOTE_EMPTY_SAMPLE", stderr.String())
	}
	if strings.Count(stderr.String(), "W_EMPTY_SAMPLE") != 1 || strings.Count(stderr.String(), "W_NOTE_EMPTY_SAMPLE") != 1 {
		t.Fatalf("stderr has duplicate warnings: %q", stderr.String())
	}

	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `<track type="0" name="Channel 2" solo="0" muted="0">`) {
		t.Fatalf("XML missing active channel track:\n%s", text)
	}
	if strings.Count(text, `<track type="0"`) != 1 {
		t.Fatalf("track count = %d, want 1", strings.Count(text, `<track type="0"`))
	}
	if !strings.Contains(text, "empty_sample_note_S01.wav") {
		t.Fatalf("XML missing S01 external src:\n%s", text)
	}
	if strings.Contains(text, "empty_sample_note_S02.wav") {
		t.Fatalf("XML unexpectedly references empty S02:\n%s", text)
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "empty_sample_note_S01.wav")); err != nil {
		t.Fatalf("S01 WAV missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "empty_sample_note_S02.wav")); !os.IsNotExist(err) {
		t.Fatalf("S02 WAV should not be written: %v", err)
	}
	if !strings.Contains(stdout.String(), "instruments: 1 external -> "+sampleDir+"\n") {
		t.Fatalf("stdout = %q, want summary with 1 instrument", stdout.String())
	}
	if !strings.Contains(stdout.String(), "instrument tracks: 1\n") {
		t.Fatalf("stdout = %q, want 1 instrument track", stdout.String())
	}
}
