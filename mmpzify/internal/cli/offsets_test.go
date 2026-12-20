package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func convertOffsetsFixture(t *testing.T) (string, string, string, string) {
	t.Helper()
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "offsets.mod", "offsets.mod")
	output := filepath.Join(dir, "offsets.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	return string(data), stdout.String(), stderr.String(), filepath.Join(dir, "offsets.samples")
}

func TestOffsetProjectTracks(t *testing.T) {
	text, _, stderr, sampleDir := convertOffsetsFixture(t)
	if strings.Contains(stderr, "W_OFFSET_LOOP_DISABLED") {
		t.Fatalf("stderr = %q, must not disable loop for an offset inside the loop", stderr)
	}
	for _, part := range []string{
		`name="Channel 1 · S01"`,
		`name="Channel 1 · S01 @256"`,
		"offsets_S01.wav",
		"offsets_S01_@256.wav",
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
	for _, name := range []string{"offsets_S01.wav", "offsets_S01_@256.wav"} {
		if _, err := os.Stat(filepath.Join(sampleDir, name)); err != nil {
			t.Fatalf("Stat(%s) error = %v", name, err)
		}
	}
	variantPath := filepath.Join(sampleDir, "offsets_S01_@256.wav")
	absVariant, err := filepath.Abs(variantPath)
	if err != nil {
		t.Fatalf("Abs() error = %v", err)
	}
	if !strings.Contains(text, `src="`+absVariant+`"`) {
		t.Fatalf("XML missing absolute variant src %q", absVariant)
	}
}

func TestRetriggerProject(t *testing.T) {
	text, _, stderr, _ := convertOffsetsFixture(t)
	for _, part := range []string{
		`<note key="57" vol="100" pan="0" len="16" pos="12"/>`,
		`<note key="57" vol="100" pan="0" len="4" pos="28"/>`,
		`<note key="57" vol="100" pan="0" len="8" pos="32"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing retrigger note %q\n%s", part, text)
		}
	}
	if strings.Contains(stderr, "W_RETRIGGER_OUT_OF_ROW") {
		t.Fatalf("stderr = %q, unexpected retrigger warning", stderr)
	}
}

func TestDelayProject(t *testing.T) {
	text, _, stderr, _ := convertOffsetsFixture(t)
	if !strings.Contains(text, `<note key="57" vol="100" pan="0" len="728" pos="40"/>`) {
		t.Fatalf("XML missing delayed note at pos 40\n%s", text)
	}
	if strings.Contains(text, `pos="36"`) {
		t.Fatalf("XML contains note at undelayed row tick 36\n%s", text)
	}
	if strings.Contains(stderr, "W_NOTE_DELAY_DROPPED") {
		t.Fatalf("stderr = %q, unexpected delay warning", stderr)
	}
}

func TestConvertSampleVariantsSummary(t *testing.T) {
	_, stdout, _, _ := convertOffsetsFixture(t)
	if !strings.Contains(stdout, "sample variants: 1 (limit 64)\n") {
		t.Fatalf("stdout = %q, want sample variants line", stdout)
	}
}
