package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func convertPitchFixture(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	input := copyFixtureFile(t, dir, "effects_pitch.mod", "effects_pitch.mod")
	output := filepath.Join(dir, "pitch.mmp")
	var stdout, stderr bytes.Buffer
	if code := runConvert([]string{input, "--output", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("runConvert() = %d, want 0; stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("ReadFile(output) error = %v", err)
	}
	return string(data), stdout.String(), stderr.String()
}

func TestArpeggioProject(t *testing.T) {
	text, _, stderr := convertPitchFixture(t)
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	for _, part := range []string{
		`<note key="57" vol="100" pan="0" len="36" pos="0">`,
		`<detuning pos="0" len="36" name="Note detuning" prog="0" tens="0" mute="0">`,
		`<time pos="0" value="0"/>`,
		`<time pos="2" value="4"/>`,
		`<time pos="4" value="7"/>`,
		`<time pos="10" value="7"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}

func TestPortamentoProject(t *testing.T) {
	text, _, _ := convertPitchFixture(t)
	for _, part := range []string{
		`<note key="59" vol="100" pan="0" len="12" pos="36">`,
		`<detuning pos="0" len="12" name="Note detuning" prog="1" tens="0" mute="0">`,
		`<time pos="0" value="-0.30135"/>`,
		`<time pos="10" value="-14"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}

func TestVibratoProject(t *testing.T) {
	text, _, _ := convertPitchFixture(t)
	for _, part := range []string{
		`<note key="57" vol="100" pan="0" len="36" pos="48">`,
		`<detuning pos="0" len="36" name="Note detuning" prog="1" tens="0" mute="0">`,
		`<time pos="0" value="0"/>`,
		`<time pos="2" value="-0.944544"/>`,
		`<time pos="6" value="-2.200146"/>`,
		`<time pos="10" value="-2.200146"/>`,
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("XML missing %q\n%s", part, text)
		}
	}
}
