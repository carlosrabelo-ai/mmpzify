package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func filterLoopFixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "mod", "effects_filter_loop.mod")
}

func convertFilterLoopFixture(t *testing.T) (string, string) {
	t.Helper()
	data, err := os.ReadFile(filterLoopFixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "effects_filter_loop.mod")
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile(input) error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	output := filepath.Join(dir, "effects_filter_loop", "effects_filter_loop.mmp")
	xmlData, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	return string(xmlData), filepath.Join(dir, "effects_filter_loop")
}

func TestFilterProject(t *testing.T) {
	xml, sampleDir := convertFilterLoopFixture(t)
	for _, want := range []string{
		`name="Channel 1 · S01 LPF"`,
		"effects_filter_loop_S01_LPF.wav",
	} {
		if !strings.Contains(xml, want) {
			t.Fatalf("XML missing %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "effects_filter_loop_S01_LPF.wav")); err != nil {
		t.Fatalf("Stat(filtered WAV) error = %v", err)
	}
}

func TestEFxProject(t *testing.T) {
	xml, sampleDir := convertFilterLoopFixture(t)
	for _, want := range []string{
		`name="Channel 3 · S01 EF002"`,
		"effects_filter_loop_S01_EF002.wav",
	} {
		if !strings.Contains(xml, want) {
			t.Fatalf("XML missing %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "effects_filter_loop_S01_EF002.wav")); err != nil {
		t.Fatalf("Stat(EFx WAV) error = %v", err)
	}
}

func TestLoopOffsetProject(t *testing.T) {
	xml, sampleDir := convertFilterLoopFixture(t)
	for _, want := range []string{
		`name="Channel 4 · S01 @256"`,
		"effects_filter_loop_S01_@256.wav",
	} {
		if !strings.Contains(xml, want) {
			t.Fatalf("XML missing %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join(sampleDir, "effects_filter_loop_S01_@256.wav")); err != nil {
		t.Fatalf("Stat(loop offset WAV) error = %v", err)
	}
}

func TestStrictEFxNoLoop(t *testing.T) {
	data, err := os.ReadFile(filterLoopFixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	data[20+0x1C] = 0
	data[20+0x1D] = 0
	dir := t.TempDir()
	input := filepath.Join(dir, "effects_filter_loop.mod")
	if err := os.WriteFile(input, data, 0o644); err != nil {
		t.Fatalf("WriteFile(input) error = %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--strict"}, &stdout, &stderr); code != 4 {
		t.Fatalf("runConvert() = %d, want 4; stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "W_EFX_NO_LOOP") {
		t.Fatalf("stderr = %q, want W_EFX_NO_LOOP", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "effects_filter_loop")); !os.IsNotExist(err) {
		t.Fatalf("output folder should not exist on strict failure: %v", err)
	}
}
