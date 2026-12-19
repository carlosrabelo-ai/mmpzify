package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func effectsRemainingFixturePath() string {
	return filepath.Join("..", "..", "..", "testdata", "mod", "effects_remaining.mod")
}

func convertEffectsRemaining(t *testing.T) (string, string, string) {
	t.Helper()
	data, err := os.ReadFile(effectsRemainingFixturePath())
	if err != nil {
		t.Fatalf("ReadFile(fixture) error = %v", err)
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "effects_remaining.mod")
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
	xmlPath := filepath.Join(dir, "effects_remaining", "effects_remaining.mmp")
	xmlData, err := os.ReadFile(xmlPath)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	return string(xmlData), stdout.String(), stderr.String()
}

func TestGlissandoProject(t *testing.T) {
	xml, _, _ := convertEffectsRemaining(t)
	if !strings.Contains(xml, `<time pos="32" value="2.013838"/>`) {
		t.Fatalf("output missing glissando semitone detune point at tick 32")
	}
	if strings.Contains(xml, "W_EFFECT_UNSUPPORTED") {
		t.Fatal("output unexpectedly contains unsupported-effect warning")
	}
}

func TestWaveformProject(t *testing.T) {
	xml, _, _ := convertEffectsRemaining(t)
	for _, want := range []string{
		`value="0.326658"`,
		`value="-2.377347"`,
		`value="78.125"`,
	} {
		if !strings.Contains(xml, want) {
			t.Fatalf("output missing waveform value %s", want)
		}
	}
}

func TestDualVolumeSlideProject(t *testing.T) {
	xml, _, _ := convertEffectsRemaining(t)
	for _, want := range []string{
		`<time pos="26" value="54.6875"/>`,
		`<time pos="34" value="73.4375"/>`,
	} {
		if !strings.Contains(xml, want) {
			t.Fatalf("output missing dual-nibble volume point %s", want)
		}
	}
}

func TestMultipleJumpProject(t *testing.T) {
	path := effectsRemainingFixturePath()
	var stdout, stderr bytes.Buffer
	if code := runPlan([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("runPlan() = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "rows: 96 ticks: 1152 bars: 6\n") {
		t.Fatalf("stdout = %q, want jumped song timing", stdout.String())
	}
	if strings.Contains(stderr.String(), "W_MULTIPLE_JUMPS") {
		t.Fatal("plan unexpectedly emitted W_MULTIPLE_JUMPS")
	}
}
