package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func copyFixtureFile(t *testing.T, dir, fixture, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "mod", fixture))
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func TestMelodySchema12(t *testing.T) {
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "one_sample.mod", "one_sample.mod")
	output := filepath.Join(dir, "melody.mmp")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `<lmms-project creator="mmpzify" creatorversion="1.2.2" version="1.0" type="song">`) {
		t.Fatalf("XML missing schema 1.2 root\n%s", text)
	}
	if !strings.Contains(text, `<pattern type="1" name="Channel 1" pos="0" muted="0" steps="16">`) {
		t.Fatalf("XML missing pattern\n%s", text)
	}
	if !strings.Contains(text, `<note key="57" vol="100" pan="0" len="768" pos="0"/>`) {
		t.Fatalf("XML missing melody note\n%s", text)
	}
	if strings.Contains(text, `<note type=`) {
		t.Fatalf("schema 1.2 notes must omit type\n%s", text)
	}
}

func TestNoteCountAndPitch(t *testing.T) {
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "one_sample.mod", "one_sample.mod")
	output := filepath.Join(dir, "notes.mmp")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(data)
	if count := strings.Count(text, `<note `); count != 1 {
		t.Fatalf("note count = %d, want 1\n%s", count, text)
	}
	if !strings.Contains(text, `key="57"`) {
		t.Fatalf("XML missing C2 key 57\n%s", text)
	}
	if !strings.Contains(text, `len="768"`) || !strings.Contains(text, `pos="0"`) {
		t.Fatalf("XML missing full-length note at pos 0\n%s", text)
	}
}

func TestTempoAutomationProject(t *testing.T) {
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "tempo.mod", "tempo.mod")
	output := filepath.Join(dir, "tempo.mmp")

	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	text := string(data)
	head := `<head timesig_numerator="4" timesig_denominator="4" mastervol="100" masterpitch="0">` +
		`<bpm id="2001" value="125" scale_type="linear"/></head>`
	if !strings.Contains(text, head) {
		t.Fatalf("XML missing automated head\n%s", text)
	}
	if strings.Contains(text, `<head bpm=`) {
		t.Fatalf("automated head must omit static bpm\n%s", text)
	}
	tempoTrack := `<track type="5" name="AUTO Tempo" solo="0" muted="0">` +
		`<automationtrack/>` +
		`<automationpattern pos="0" len="768" name="bpm" prog="0" tens="0" mute="0">` +
		`<time pos="0" value="125"/><time pos="48" value="250"/><time pos="96" value="300"/><object id="2001"/>` +
		`</automationpattern></track>`
	if !strings.Contains(text, tempoTrack) {
		t.Fatalf("XML missing tempo automation track\n%s", text)
	}
	if strings.Contains(text, `<track type="0"`) {
		t.Fatalf("tempo fixture has no notes and must not emit instrument tracks\n%s", text)
	}
	if !strings.Contains(stdout.String(), "instruments: 0 external -> ") ||
		!strings.Contains(stdout.String(), "instrument tracks: 0\n") {
		t.Fatalf("stdout = %q, want zero instrument counts", stdout.String())
	}
}
