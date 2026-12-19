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
	if !strings.Contains(stderr, "W_OFFSET_LOOP_DISABLED") {
		t.Fatalf("stderr = %q, want W_OFFSET_LOOP_DISABLED", stderr)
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

func TestConvertSampleVariantsSummary(t *testing.T) {
	_, stdout, _, _ := convertOffsetsFixture(t)
	if !strings.Contains(stdout, "sample variants: 1 (limit 64)\n") {
		t.Fatalf("stdout = %q, want sample variants line", stdout)
	}
}
